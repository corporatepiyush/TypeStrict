package main

import (
	"encoding/binary"
	"fmt"
	"strconv"
)

const (
	maxDirCount       = 2500
	maxFileCount      = 800
	expectedFileCount = 739
	iterations        = 10
)

type fsErrKind uint8

const (
	errDuplicate fsErrKind = iota + 1
	errMissing
)

type fsError struct {
	kind fsErrKind
	name string
}

func (e *fsError) Error() string {
	if e.kind == errDuplicate {
		return "error: duplicate " + e.name
	}
	return "error: missing " + e.name
}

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

func (d *dir) addDirectory(name string, child *dir) (*dir, *fsError) {
	if d.find(name) >= 0 {
		return nil, &fsError{kind: errDuplicate, name: name}
	}
	if d.index != nil {
		d.index[name] = len(d.entries)
	} else if len(d.entries) == 16 {
		d.upgradeIndex()
		d.index[name] = len(d.entries)
	}
	d.entries = append(d.entries, dirEntry{name: name, dir: child})
	return child, nil
}

func (d *dir) addFile(name string, f *file) (*file, *fsError) {
	if d.find(name) >= 0 {
		return nil, &fsError{kind: errDuplicate, name: name}
	}
	if d.index != nil {
		d.index[name] = len(d.entries)
	} else if len(d.entries) == 16 {
		d.upgradeIndex()
		d.index[name] = len(d.entries)
	}
	d.entries = append(d.entries, dirEntry{name: name, file: f})
	return f, nil
}

func (d *dir) rmFile(name string) *fsError {
	idx := d.find(name)
	if idx < 0 {
		return &fsError{kind: errMissing, name: name}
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
	return nil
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

var childDirNames = [15]string{
	"dir-00", "dir-01", "dir-02", "dir-03", "dir-04",
	"dir-05", "dir-06", "dir-07", "dir-08", "dir-09",
	"dir-10", "dir-11", "dir-12", "dir-13", "dir-14",
}

func setupDirectory() (*dir, *fsError) {
	const totalDirs = maxDirCount + 1
	dirPool := make([]dir, totalDirs)
	filePool := make([]file, maxFileCount)
	dirs := make([]*dir, 1, totalDirs)
	dirs[0] = &dirPool[0]

	entrySlab := make([]dirEntry, 0, (totalDirs/15+2)*16+maxFileCount)

	for idx := 0; idx < len(dirs) && len(dirs) <= maxDirCount; idx++ {
		parent := dirs[idx]
		rem := totalDirs - len(dirs)
		if rem > 15 {
			rem = 15
		}
		base := len(entrySlab)
		entrySlab = entrySlab[:base+rem+1]
		parent.entries = entrySlab[base : base : base+rem+1]
		for i := 0; i < rem; i++ {
			child := &dirPool[len(dirs)]
			if _, err := parent.addDirectory(childDirNames[i], child); err != nil {
				return nil, err
			}
			dirs = append(dirs, child)
		}
	}

	fileNameBuf := make([]byte, 0, maxFileCount*9)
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
	dirCount := len(dirs)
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
		target := dirs[(fileCounter*107)%dirCount]
		if target.entries == nil {
			base := len(entrySlab)
			entrySlab = entrySlab[:base+1]
			target.entries = entrySlab[base : base : base+1]
		}
		name := fileNames[fileNameOffsets[fileCounter]:fileNameOffsets[fileCounter+1]]
		if _, err := target.addFile(name, f); err != nil {
			return nil, err
		}
	}

	return dirs[0], nil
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

// Post-order traversal matching async forEachDirectoryRecursively(): visits subdirs before parent, excludes root.
func pruneSubdirs(d *dir, counter, bytesDeleted *int) *fsError {
	for i := range d.entries {
		sub := d.entries[i].dir
		if sub == nil {
			continue
		}
		if err := pruneSubdirs(sub, counter, bytesDeleted); err != nil {
			return err
		}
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
			if err := sub.rmFile(stackBuf[j]); err != nil {
				return err
			}
		}
		for _, name := range overflow {
			if err := sub.rmFile(name); err != nil {
				return err
			}
		}
		*bytesDeleted += oldTotalSize - sub.totalFileSize()
	}
	return nil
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
		root, err := setupDirectory()
		if err != nil {
			fmt.Println(err.Error())
			return
		}

		swapAllFiles(root, &lastHash)

		bytesDeleted := 0
		counter := 0
		if err := pruneSubdirs(root, &counter, &bytesDeleted); err != nil {
			fmt.Println(err.Error())
			return
		}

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
