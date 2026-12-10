package usecases

import (
	"bytes"
	"path/filepath"
	"regexp"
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

var homePattern = regexp.MustCompile(`/ho` + `me/` + `[^\s"'\x60(){}<>,;]+`)

func binaryReason(path string, data []byte) string {
	if binaryExt[strings.ToLower(filepath.Ext(path))] {
		return "binary extension"
	}
	if bytes.IndexByte(data, 0) >= 0 || !utf8.Valid(data) {
		return "binary content or non-UTF-8"
	}
	return ""
}

func scanHomePaths(content string) []Finding {
	var findings []Finding
	for number, line := range strings.Split(content, "\n") {
		for _, span := range homePattern.FindAllStringIndex(line, -1) {
			value := line[span[0]:span[1]]
			allowed := false
			for _, user := range []string{"user", "[username]", "alice"} {
				prefix := "/ho" + "me/" + user
				if value == prefix || strings.HasPrefix(value, prefix+"/") {
					allowed = true
					break
				}
			}
			if !allowed {
				findings = append(findings, Finding{number + 1, span[0] + 1, value, "forbidden home path"})
			}
		}
	}
	return findings
}
