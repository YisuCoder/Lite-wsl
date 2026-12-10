package wsl

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"
)

// VHDX 布局参考 [MS-VHDX]：文件标识、两张区域表（192 KiB / 256 KiB）、
// 元数据区域表（region table 中 GUID 8B7CA206-4790-4B9A-B8FE-575F050F886E），
// 元数据项 Virtual Disk Size（2FA54224-CD1B-4876-B211-5DBED83BF4B8）为 uint64 字节数。
// 该值只用于和文件字节数区分展示，任何格式异常都不应让详情页失败。
const (
	vhdxFileIdentifier    = "vhdxfile"
	vhdxRegionSignature   = "regi"
	vhdxMetadataSignature = "metadata"

	vhdxRegionEntrySize   = 32
	vhdxMetadataEntrySize = 32
	vhdxMetadataHeader    = 32

	maxVHDXRegionEntries   = 2048
	maxVHDXMetadataEntries = 2048
	maxVHDXCapacity        = 1 << 50 // 1 PiB；超出视为损坏或非 VHDX
)

var (
	vhdxRegionTableOffsets = []int64{192 << 10, 256 << 10}
	vhdxMetadataRegionGUID = "8B7CA206-4790-4B9A-B8FE-575F050F886E"
	vhdxVirtualSizeGUID    = "2FA54224-CD1B-4876-B211-5DBED83BF4B8"
)

type vhdxRegion struct {
	offset, length int64
}

// VHDXCapacity 返回 VHDX 的虚拟容量（字节），即发行版可用的容量上限。
// 它和 VHDBytes（文件在磁盘上的字节数）是不同概念：动态扩展的 VHD 文件通常远小于容量。
// 只读取文件头、区域表与元数据表，不读取 BAT 或数据区域。
func VHDXCapacity(path string) (int64, bool) {
	f, e := os.Open(path)
	if e != nil {
		return 0, false
	}
	defer f.Close()

	var ident [8]byte
	if _, e := io.ReadFull(f, ident[:]); e != nil || string(ident[:]) != vhdxFileIdentifier {
		return 0, false
	}
	for _, off := range vhdxRegionTableOffsets {
		regions, ok := readVHDXRegionTable(f, off)
		if !ok {
			continue
		}
		metadata, ok := regions[vhdxMetadataRegionGUID]
		if !ok {
			continue
		}
		if size, ok := readVHDXVirtualSize(f, metadata); ok {
			return size, true
		}
	}
	return 0, false
}

func readVHDXRegionTable(f *os.File, offset int64) (map[string]vhdxRegion, bool) {
	var header [16]byte
	if _, e := f.ReadAt(header[:], offset); e != nil {
		return nil, false
	}
	if string(header[:4]) != vhdxRegionSignature {
		return nil, false
	}
	count := int(binary.LittleEndian.Uint32(header[8:12]))
	if count <= 0 || count > maxVHDXRegionEntries {
		return nil, false
	}
	buf := make([]byte, count*vhdxRegionEntrySize)
	if _, e := f.ReadAt(buf, offset+int64(len(header))); e != nil {
		return nil, false
	}
	regions := make(map[string]vhdxRegion, count)
	for i := 0; i < count; i++ {
		entry := buf[i*vhdxRegionEntrySize:]
		id := guidString(entry[:16])
		if id == "" {
			continue
		}
		regions[id] = vhdxRegion{
			offset: int64(binary.LittleEndian.Uint64(entry[16:24])),
			length: int64(binary.LittleEndian.Uint32(entry[24:28])),
		}
	}
	return regions, len(regions) > 0
}

func readVHDXVirtualSize(f *os.File, region vhdxRegion) (int64, bool) {
	if region.offset < 0 || region.length < vhdxMetadataHeader {
		return 0, false
	}
	var header [vhdxMetadataHeader]byte
	if _, e := f.ReadAt(header[:], region.offset); e != nil {
		return 0, false
	}
	if string(header[:8]) != vhdxMetadataSignature {
		return 0, false
	}
	count := int(binary.LittleEndian.Uint16(header[10:12]))
	if count <= 0 || count > maxVHDXMetadataEntries {
		return 0, false
	}
	buf := make([]byte, count*vhdxMetadataEntrySize)
	if _, e := f.ReadAt(buf, region.offset+vhdxMetadataHeader); e != nil {
		return 0, false
	}
	for i := 0; i < count; i++ {
		entry := buf[i*vhdxMetadataEntrySize:]
		if guidString(entry[:16]) != vhdxVirtualSizeGUID {
			continue
		}
		itemOffset := int64(binary.LittleEndian.Uint32(entry[16:20]))
		itemLength := int64(binary.LittleEndian.Uint32(entry[20:24]))
		if itemLength < 8 || itemOffset < 0 || itemOffset+8 > region.length {
			return 0, false
		}
		var raw [8]byte
		if _, e := f.ReadAt(raw[:], region.offset+itemOffset); e != nil {
			return 0, false
		}
		size := int64(binary.LittleEndian.Uint64(raw[:]))
		if size <= 0 || size > maxVHDXCapacity {
			return 0, false
		}
		return size, true
	}
	return 0, false
}

// guidString 把 VHDX 中的 GUID 字节序（Data1/2/3 小端，Data4 原样）转成规范的大写字符串。
func guidString(b []byte) string {
	if len(b) < 16 {
		return ""
	}
	return fmt.Sprintf("%02X%02X%02X%02X-%02X%02X-%02X%02X-%02X%02X-%02X%02X%02X%02X%02X%02X",
		b[3], b[2], b[1], b[0], b[5], b[4], b[7], b[6], b[8], b[9], b[10], b[11], b[12], b[13], b[14], b[15])
}

// guidBytes 是 guidString 的逆运算，供测试构造真实的区域表字节。
func guidBytes(s string) ([]byte, bool) {
	clean := strings.ReplaceAll(strings.TrimSpace(s), "-", "")
	if len(clean) != 32 {
		return nil, false
	}
	raw, e := hex.DecodeString(clean)
	if e != nil {
		return nil, false
	}
	return []byte{
		raw[3], raw[2], raw[1], raw[0], raw[5], raw[4], raw[7], raw[6],
		raw[8], raw[9], raw[10], raw[11], raw[12], raw[13], raw[14], raw[15],
	}, true
}
