package wsl

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

const (
	testMetadataRegionGUID = "8B7CA206-4790-4B9A-B8FE-575F050F886E"
	testVirtualSizeGUID    = "2FA54224-CD1B-4876-B211-5DBED83BF4B8"
	testBATRegionGUID      = "2DC27766-F623-4200-9D64-115E9BFD4A08"
)

// buildVHDX 按 [MS-VHDX] 的最小结构写一个可解析的 VHDX：
// 文件标识 / 区域表（192 KiB）/ 元数据表（2 MiB）/ Virtual Disk Size 元数据项。
// 结构与真实 WSL 生成的 ext4.vhdx 一致（已用真实文件只读核对）。
func buildVHDX(t *testing.T, capacity uint64) string {
	t.Helper()
	const (
		regionOffset   = 192 << 10
		metadataOffset = 2 << 20
		metadataLength = 1 << 20
		itemOffset     = 1 << 16
	)
	fileSize := metadataOffset + itemOffset + 64
	buf := make([]byte, fileSize)
	copy(buf, vhdxFileIdentifier)

	writeGUID := func(at int, s string) {
		b, ok := guidBytes(s)
		if !ok {
			t.Fatalf("guid %q", s)
		}
		copy(buf[at:], b)
	}

	// 区域表：BAT 与元数据区域。
	copy(buf[regionOffset:], vhdxRegionSignature)
	binary.LittleEndian.PutUint32(buf[regionOffset+8:], 2)
	entry := regionOffset + 16
	writeGUID(entry, testBATRegionGUID)
	binary.LittleEndian.PutUint64(buf[entry+16:], 3<<20)
	binary.LittleEndian.PutUint32(buf[entry+24:], 9<<20)
	binary.LittleEndian.PutUint32(buf[entry+28:], 1)
	entry += vhdxRegionEntrySize
	writeGUID(entry, testMetadataRegionGUID)
	binary.LittleEndian.PutUint64(buf[entry+16:], metadataOffset)
	binary.LittleEndian.PutUint32(buf[entry+24:], metadataLength)
	binary.LittleEndian.PutUint32(buf[entry+28:], 1)

	// 元数据表：前两项是 Virtual Disk Id 与 Virtual Disk Size。
	copy(buf[metadataOffset:], vhdxMetadataSignature)
	binary.LittleEndian.PutUint16(buf[metadataOffset+10:], 3)
	item := metadataOffset + vhdxMetadataHeader
	writeGUID(item, testBATRegionGUID)
	binary.LittleEndian.PutUint32(buf[item+16:], itemOffset)
	binary.LittleEndian.PutUint32(buf[item+20:], 8)
	binary.LittleEndian.PutUint32(buf[item+24:], 6)
	item += vhdxMetadataEntrySize
	writeGUID(item, testVirtualSizeGUID)
	binary.LittleEndian.PutUint32(buf[item+16:], itemOffset+8)
	binary.LittleEndian.PutUint32(buf[item+20:], 8)
	binary.LittleEndian.PutUint32(buf[item+24:], 6)
	item += vhdxMetadataEntrySize
	writeGUID(item, "8141BF1D-A96F-4709-BA47-F233A8FAAB5F")
	binary.LittleEndian.PutUint32(buf[item+16:], itemOffset+16)
	binary.LittleEndian.PutUint32(buf[item+20:], 4)
	binary.LittleEndian.PutUint32(buf[item+24:], 6)

	binary.LittleEndian.PutUint64(buf[metadataOffset+itemOffset+8:], capacity)
	binary.LittleEndian.PutUint32(buf[metadataOffset+itemOffset+16:], 512)

	path := filepath.Join(t.TempDir(), "ext4.vhdx")
	if e := os.WriteFile(path, buf, 0600); e != nil {
		t.Fatal(e)
	}
	return path
}

func TestVHDXCapacityReadsVirtualSizeNotFileBytes(t *testing.T) {
	const capacity = 1 << 40 // 1 TiB，WSL 默认虚拟容量
	path := buildVHDX(t, capacity)
	got, ok := VHDXCapacity(path)
	if !ok || got != capacity {
		t.Fatalf("capacity=%d ok=%v", got, ok)
	}
	fi, e := os.Stat(path)
	if e != nil {
		t.Fatal(e)
	}
	if fi.Size() >= capacity {
		t.Fatalf("测试文件应远小于虚拟容量: %d", fi.Size())
	}
}

func TestVHDXCapacityRejectsNonVHDX(t *testing.T) {
	dir := t.TempDir()
	cases := map[string][]byte{
		"empty":     nil,
		"not-vhdx":  []byte("this is a raw tar archive"),
		"truncated": []byte(vhdxFileIdentifier),
	}
	for name, content := range cases {
		path := filepath.Join(dir, name+".vhdx")
		if e := os.WriteFile(path, content, 0600); e != nil {
			t.Fatal(e)
		}
		if size, ok := VHDXCapacity(path); ok {
			t.Fatalf("%s: 误判为 VHDX (%d)", name, size)
		}
	}
	if _, ok := VHDXCapacity(filepath.Join(dir, "missing.vhdx")); ok {
		t.Fatal("缺失文件应返回未知")
	}
}

func TestGUIDRoundTrip(t *testing.T) {
	for _, s := range []string{testVirtualSizeGUID, testMetadataRegionGUID, testBATRegionGUID} {
		b, ok := guidBytes(s)
		if !ok || guidString(b) != s {
			t.Fatalf("%s → %v → %q", s, b, guidString(b))
		}
	}
	if _, ok := guidBytes("nope"); ok {
		t.Fatal("非法 GUID 应失败")
	}
}

// TestVHDXCapacityRealFile 只在提供真实 VHDX 路径时运行，用于只读核对解析器与 WSL 生成文件是否一致。
func TestVHDXCapacityRealFile(t *testing.T) {
	path := os.Getenv("LITE_WSL_REAL_VHDX")
	if path == "" {
		t.Skip("设置 LITE_WSL_REAL_VHDX 后可只读核对真实 VHDX")
	}
	size, ok := VHDXCapacity(path)
	if !ok {
		t.Fatalf("无法解析真实 VHDX: %s", path)
	}
	fi, e := os.Stat(path)
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("虚拟容量 %d 字节，文件字节 %d", size, fi.Size())
	if size <= 0 || fi.Size() <= 0 {
		t.Fatalf("容量 %d 文件 %d", size, fi.Size())
	}
}
