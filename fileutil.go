package main

import (
	"bufio"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

func ReadFileUnsafe(file string, removeNewline bool) string {
	content, err := ReadFile(file)

	if err != nil {
		log.Printf("- Failed to read '%s'", file)
		return content
	}

	lastByte, cb := LastByte(content)

	if removeNewline && lastByte == 10 {
		cb = cb[:len(cb)-1]
		return string(cb)
	}

	return content
}

func ReadFile(file string) (string, error) {
	dat, err := os.ReadFile(file)
	return string(dat), err
}

func ReadUserTokens() map[string]UserToken {
	dat, err := os.ReadFile("user_tokens.json")
	if err != nil {
		return map[string]UserToken{}
	}

	var tokens map[string]UserToken
	if err := json.Unmarshal(dat, &tokens); err != nil || tokens == nil {
		return map[string]UserToken{}
	}

	return tokens
}

func WriteToFile(file string, content string) error {
	data := []byte(content)
	err := os.WriteFile(file, data, 0600)

	if err != nil {
		log.Printf("- Failed to read '%s'", file)
	}

	return err
}

func IsDirectory(path string) (bool, error) {
	fi, err := os.Stat(path)

	if err != nil {
		return false, err
	}

	if fi.Mode().IsDir() {
		return true, nil
	} else {
		return false, nil
	}
}

func GetFileContentTypeExt(out *os.File, file string) (string, error) {
	ext := filepath.Ext(file)
	chr := "; charset=utf-8"

	switch ext {
	case ".txt", ".text":
		return "text/plain" + chr, nil
	case ".htm", ".html":
		return "text/html", nil
	case ".css":
		return "text/css", nil
	case ".js", ".mjs":
		return "application/javascript", nil
	case ".sh", ".zsh", ".ksh", ".bash", ".fish":
		return "text/x-shellscript" + chr, nil
	case ".diff", ".patch":
		return "text/x-diff" + chr, nil
	case ".json":
		return "application/json" + chr, nil
	case ".mov":
		return "video/quicktime", nil
	case ".m3u8":
		return "application/vnd.apple.mpegurl", nil
	case ".m3u":
		return "audio/mpegurl", nil
		// net/http's util returns application/zip which is less specific than I would like
	case ".apk", ".apks", ".apkm", ".xapk":
		return "application/vnd.android.package-archive; charset=binary", nil
		// net/http incorrectly detects us-ascii as utf-8. omitting because torrent files
		// are almost always in binary format & not plain text.
	case ".torrent":
		return "application/x-bittorrent", nil
	}

	return GetFileContentType(out)
}

// GetFileContentType detects the content type
// and returns a valid MIME type
func GetFileContentType(out *os.File) (string, error) {
	// Only the first 512 bytes are used to sniff the content type.
	buffer := make([]byte, 512)

	_, err := out.Read(buffer)
	if err != nil {
		return "", err
	}

	// Use the net/http package's handy DetectContentType function. Always returns a valid
	// content-type by returning "application/octet-stream" if no others seemed to match.
	contentType := http.DetectContentType(buffer)

	return contentType, nil
}

// ReadLines reads a whole file into memory
// and returns a slice of its lines.
func ReadLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

// ReadNonEmptyLines reads non-empty lines
// using ReadLines and a filter.
func ReadNonEmptyLines(file string, prefix string) (ret []string) {
	lines, err := ReadLines(file)

	if err != nil {
		return []string{}
	}

	for _, s := range lines {
		lastByte, _ := LastByte(s)

		// If not a blank line
		if len(s) > 1 || lastByte != 10 {
			ret = append(ret, prefix+s)
		}
	}

	return ret
}

func SafeMkdir(dir string) {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		err := os.Mkdir(dir, ownerPerm)

		if err != nil {
			log.Fatalf("- Error making '%s' - %v", dir, err)
		}
	}
}

func Filter(ss []fs.FileInfo, test func(fs.FileInfo) bool) (ret []fs.FileInfo) {
	for _, s := range ss {
		if test(s) {
			ret = append(ret, s)
		}
	}
	return
}
