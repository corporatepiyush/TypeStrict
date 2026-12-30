package main

import (
	"encoding/binary"
	"fmt"
	"strconv"
)

const (
	maxDirCount       = 5000
	maxFileCount      = 1200
	expectedFileCount = 1108
	iterations        = 12
)

type file struct {
	data []byte
}

// float64BitsToInt32 implements exact ECMAScript ToInt32 on IEEE-754 float64 bits.
func float64BitsToInt32(bits uint64) int32 {
	e := int((bits>>52)&0x7ff) - 1023
	if uint(e) >= 84 {
		return 0
	}
	mant := (uint64(1) << 52) | (bits & ((uint64(1) << 52) - 1))
	var mag uint32
	if e <= 52 {
		mag = uint32(mant >> uint(52-e))
	} else {
		mag = uint32(mant) << uint(e-52)
	}
	if bits>>63 != 0 {
		return -int32(mag)
	}
	return int32(mag)
}

func (f *file) swapByteOrder() int32 {
	var hash int32 = 0x1a2b3c4d
	data := f.data
	limit := len(data) &^ 7
	for i := 0; i < limit; i += 8 {
		b := data[i : i+8 : i+8]
		bits := binary.LittleEndian.Uint64(b)
		binary.BigEndian.PutUint64(b, bits)
		hash ^= float64BitsToInt32(bits)
	}
	return hash
}

type dirEntry struct {
	name string
	file *file
	dir  *dir
}

// dir is an insertion-ordered directory with duplicate checking and O(1) lookup
// (inline linear scan for <= 16 entries, upgrading to a map for larger directories).
type dir struct {
	entries []dirEntry
	index   map[string]int
}

func (d *dir) find(name string) int {
	if d.index != nil {
		if idx, ok := d.index[name]; ok {
			return idx
		}
		return -1
	}
	for i := range d.entries {
		if d.entries[i].name == name {
			return i
		}
	}
	return -1
}

func (d *dir) upgradeIndex() {
	d.index = make(map[string]int, len(d.entries)*2)
	for i := range d.entries {
		d.index[d.entries[i].name] = i
	}
}

func (d *dir) addDirectory(name string, child *dir) *dir {
	if d.find(name) >= 0 {
		panic("duplicate entry: " + name)
	}
	if d.index != nil {
		d.index[name] = len(d.entries)
	} else if len(d.entries) == 16 {
		d.upgradeIndex()
		d.index[name] = len(d.entries)
	}
	d.entries = append(d.entries, dirEntry{name: name, dir: child})
	return child
}

func (d *dir) addFile(name string, f *file) *file {
	if d.find(name) >= 0 {
		panic("duplicate entry: " + name)
	}
	if d.index != nil {
		d.index[name] = len(d.entries)
	} else if len(d.entries) == 16 {
		d.upgradeIndex()
		d.index[name] = len(d.entries)
	}
	d.entries = append(d.entries, dirEntry{name: name, file: f})
	return f
}

func (d *dir) rm(name string) bool {
	idx := d.find(name)
	if idx < 0 {
		return false
	}
	if d.index != nil {
		delete(d.index, name)
	}
	copy(d.entries[idx:], d.entries[idx+1:])
	d.entries[len(d.entries)-1] = dirEntry{}
	d.entries = d.entries[:len(d.entries)-1]
	if d.index != nil {
		for i := idx; i < len(d.entries); i++ {
			d.index[d.entries[i].name] = i
		}
	}
	return true
}

func (d *dir) fileCount() int {
	count := 0
	for i := range d.entries {
		if d.entries[i].file != nil {
			count++
		}
	}
	return count
}

func (d *dir) totalFileSize() int {
	size := 0
	for i := range d.entries {
		e := &d.entries[i]
		if e.dir != nil {
			size += e.dir.totalFileSize()
		} else {
			size += len(e.file.data)
		}
	}
	return size
}

func setupDirectory() *dir {
	dirPool := make([]dir, maxDirCount)
	filePool := make([]file, maxFileCount)
	dirs := make([]*dir, 1, maxDirCount)
	dirs[0] = &dirPool[0]

	// Contiguous backing buffer for freshly generated dir names ("dir-0001".."dir-4999").
	dirNameBuf := make([]byte, maxDirCount*8)
	for id := 1; id < maxDirCount; id++ {
		off := id * 8
		b := dirNameBuf[off : off+8 : off+8]
		b[0] = 'd'
		b[1] = 'i'
		b[2] = 'r'
		b[3] = '-'
		b[4] = byte('0' + (id/1000)%10)
		b[5] = byte('0' + (id/100)%10)
		b[6] = byte('0' + (id/10)%10)
		b[7] = byte('0' + id%10)
	}
	dirNames := string(dirNameBuf)

	// Slab for directory entry slices: parent dirs receive up to 15 subdirs + optional file.
	entrySlab := make([]dirEntry, 0, (maxDirCount/15+2)*16+maxFileCount)

	for idx := 0; idx < len(dirs) && len(dirs) < maxDirCount; idx++ {
		parent := dirs[idx]
		rem := maxDirCount - len(dirs)
		if rem > 15 {
			rem = 15
		}
		base := len(entrySlab)
		entrySlab = entrySlab[:base+rem+1]
		parent.entries = entrySlab[base : base : base+rem+1]
		for i := 0; i < rem; i++ {
			id := len(dirs)
			child := &dirPool[id]
			parent.addDirectory(dirNames[id*8:id*8+8], child)
			dirs = append(dirs, child)
		}
	}

	// Contiguous backing buffers for freshly generated file names and file byte payloads.
	fileNameBuf := make([]byte, 0, maxFileCount*10)
	var fileNameOffsets [maxFileCount + 1]int
	var fileSizes [maxFileCount]int
	totalBytes := 0
	for fc := 0; fc < maxFileCount; fc++ {
		fileNameOffsets[fc] = len(fileNameBuf)
		fileNameBuf = append(fileNameBuf, "file-"...)
		fileNameBuf = strconv.AppendInt(fileNameBuf, int64(fc), 10)
		numBytes := int(float64(fc+1)*1192.18851371) % 2056
		fileSizes[fc] = numBytes
		totalBytes += numBytes
	}
	fileNameOffsets[maxFileCount] = len(fileNameBuf)
	fileNames := string(fileNameBuf)

	dataArena := make([]byte, totalBytes)
	dataOff := 0
	for fileCounter := 0; fileCounter < maxFileCount; fileCounter++ {
		numBytes := fileSizes[fileCounter]
		nextCounter := fileCounter + 2
		data := dataArena[dataOff : dataOff+numBytes : dataOff+numBytes]
		dataOff += numBytes
		for i := 0; i < numBytes; i++ {
			data[i] = byte(i + nextCounter)
		}
		f := &filePool[fileCounter]
		f.data = data
		target := dirs[(fileCounter*107)%len(dirs)]
		if target.entries == nil {
			base := len(entrySlab)
			entrySlab = entrySlab[:base+1]
			target.entries = entrySlab[base : base : base+1]
		}
		name := fileNames[fileNameOffsets[fileCounter]:fileNameOffsets[fileCounter+1]]
		target.addFile(name, f)
	}

	return dirs[0]
}

func swapAllFiles(d *dir, lastHash *int32) {
	for i := range d.entries {
		e := &d.entries[i]
		if e.dir != nil {
			swapAllFiles(e.dir, lastHash)
		} else {
			*lastHash = e.file.swapByteOrder()
		}
	}
}

// Post-order traversal matching forEachDirectoryRecursively(): visits subdirs before parent, excludes root.
func pruneSubdirs(d *dir, counter, bytesDeleted *int) {
	for i := range d.entries {
		sub := d.entries[i].dir
		if sub == nil {
			continue
		}
		pruneSubdirs(sub, counter, bytesDeleted)
		oldTotalSize := sub.totalFileSize()
		if sub.fileCount() == 0 {
			continue
		}
		*counter++
		if *counter%13 != 0 {
			continue
		}
		var stackBuf [16]string
		n := 0
		var overflow []string
		for j := range sub.entries {
			if sub.entries[j].file != nil {
				if n < len(stackBuf) {
					stackBuf[n] = sub.entries[j].name
					n++
				} else {
					overflow = append(overflow, sub.entries[j].name)
				}
			}
		}
		for j := 0; j < n; j++ {
			if !sub.rm(stackBuf[j]) {
				panic("rm failed")
			}
		}
		for _, name := range overflow {
			if !sub.rm(name) {
				panic("rm failed")
			}
		}
		*bytesDeleted += oldTotalSize - sub.totalFileSize()
	}
}

func visitCount(d *dir, files, dirs *int) {
	*dirs++
	for i := range d.entries {
		e := &d.entries[i]
		if e.dir != nil {
			visitCount(e.dir, files, dirs)
		} else {
			*files++
		}
	}
}

func visitDracula(d *dir, bytes *int) {
	for i := range d.entries {
		e := &d.entries[i]
		if e.dir != nil {
			visitDracula(e.dir, bytes)
		} else {
			*bytes += len(e.file.data)
		}
	}
}

func collectFileStats(d *dir, files, bytes *int) {
	for i := range d.entries {
		e := &d.entries[i]
		if e.dir != nil {
			collectFileStats(e.dir, files, bytes)
		} else {
			*files++
			*bytes += len(e.file.data)
		}
	}
}

func countSubdirs(d *dir) int {
	count := 0
	for i := range d.entries {
		if sub := d.entries[i].dir; sub != nil {
			count += countSubdirs(sub) + 1
		}
	}
	return count
}

func main() {
	totalFiles := 0
	totalDirs := 0
	totalBytes := 0
	totalDeleted := 0
	var lastHash int32
	valid := true

	for iter := 0; iter < iterations; iter++ {
		root := setupDirectory()

		swapAllFiles(root, &lastHash)

		bytesDeleted := 0
		counter := 0
		pruneSubdirs(root, &counter, &bytesDeleted)

		cvFiles, cvDirs := 0, 0
		visitCount(root, &cvFiles, &cvDirs)

		draculaBytes := 0
		visitDracula(root, &draculaBytes)

		fileCount, fileBytes := 0, 0
		collectFileStats(root, &fileCount, &fileBytes)

		dirCount := 1 + countSubdirs(root)

		iterOk := bytesDeleted > 0 &&
			cvFiles == fileCount &&
			draculaBytes == fileBytes &&
			cvDirs == dirCount &&
			fileCount == expectedFileCount
		valid = valid && iterOk
		totalFiles += fileCount
		totalDirs += dirCount
		totalBytes += fileBytes
		totalDeleted += bytesDeleted
	}

	fmt.Printf("files=%d dirs=%d bytes=%d deleted=%d hash=%d valid=%t\n",
		totalFiles, totalDirs, totalBytes, totalDeleted, lastHash, valid)
}
