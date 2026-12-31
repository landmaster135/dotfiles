package config_filter

import (
	"bytes"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

var binaryExt = map[string]bool{
	".exe": true, ".dll": true, ".so": true, ".dylib": true, ".a": true, ".o": true,
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true, ".bmp": true, ".tiff": true,
	".mp3": true, ".mp4": true, ".pdf": true, ".zip": true, ".gz": true, ".tar": true, ".db": true,
	".doc": true, ".docx": true, ".xls": true, ".xlsx": true, ".ppt": true, ".pptx": true,
	".svg": true, ".avi": true, ".mov": true, ".wmv": true, ".flv": true, ".mkv": true,
	".7z": true, ".rar": true, ".bz2": true, ".bin": true, ".dat": true, ".sqlite": true, ".sqlite3": true, ".obj": true,
}

func BinaryReason(path string, data []byte) string {
	if !IsDockerfile(path) && binaryExt[strings.ToLower(filepath.Ext(path))] {
		return "binary extension"
	}
	if bytes.IndexByte(data, 0) >= 0 || !utf8.Valid(data) {
		return "binary content or non-UTF-8"
	}
	return ""
}
