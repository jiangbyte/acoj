package storage

import (
	"path"
	"strings"

	"github.com/jiangbyte/light-gozero/common/appcfg"
	"github.com/jiangbyte/light-gozero/common/errorx"
)

// 头像仅允许位图类图片（不含 svg，防 XSS）。
var avatarImageExts = map[string]struct{}{
	"jpg": {}, "jpeg": {}, "png": {}, "gif": {}, "webp": {}, "bmp": {},
}

// 一律拒绝的 Content-Type（可导致存储型 XSS / 脚本执行）。
var deniedContentTypes = map[string]struct{}{
	"text/html":                {},
	"application/xhtml+xml":    {},
	"application/javascript":   {},
	"text/javascript":          {},
	"application/x-javascript": {},
	"image/svg+xml":            {},
}

var safeAvatarContentTypes = map[string]struct{}{
	"image/jpeg": {},
	"image/jpg":  {},
	"image/png":  {},
	"image/gif":  {},
	"image/webp": {},
	"image/bmp":  {},
}

// ParseAllowedExtensions 解析逗号/空格分隔扩展名；`*` 表示不限制扩展名。
func ParseAllowedExtensions(raw string) (allowAll bool, set map[string]struct{}) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		raw = appcfg.DefaultStorageAllowedExtensions
	}
	set = make(map[string]struct{})
	for _, part := range strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ';' || r == ' ' || r == '\t' || r == '\n'
	}) {
		ext := normalizeExt(part)
		if ext == "" {
			continue
		}
		if ext == "*" {
			return true, nil
		}
		set[ext] = struct{}{}
	}
	if len(set) == 0 {
		return ParseAllowedExtensions(appcfg.DefaultStorageAllowedExtensions)
	}
	return false, set
}

func normalizeExt(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	s = strings.TrimPrefix(s, ".")
	return s
}

// ExtOfFilename 取清洗后的扩展名（小写、无点）；无扩展名返回空。
func ExtOfFilename(name string) string {
	base := path.Base(strings.TrimSpace(name))
	i := strings.LastIndex(base, ".")
	if i < 0 || i == len(base)-1 {
		return ""
	}
	return normalizeExt(base[i+1:])
}

// IsAvatarImageExt 是否允许作为头像图片扩展名。
func IsAvatarImageExt(ext string) bool {
	_, ok := avatarImageExts[normalizeExt(ext)]
	return ok
}

// IsSafeAvatarContentType 头像可读的安全图片 MIME。
func IsSafeAvatarContentType(contentType string) bool {
	ct := strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0]))
	_, ok := safeAvatarContentTypes[ct]
	return ok
}

// ContentTypeFromImageExt 按扩展名推断图片 MIME。
func ContentTypeFromImageExt(ext string) string {
	switch normalizeExt(ext) {
	case "jpg", "jpeg":
		return "image/jpeg"
	case "png":
		return "image/png"
	case "gif":
		return "image/gif"
	case "webp":
		return "image/webp"
	case "bmp":
		return "image/bmp"
	default:
		return "application/octet-stream"
	}
}

// ResolveAvatarContentType 校验并返回可安全 inline 输出的头像 Content-Type。
func ResolveAvatarContentType(storedCT, originalName string) (string, error) {
	ext := ExtOfFilename(originalName)
	if !IsAvatarImageExt(ext) {
		return "", errorx.New(404, "头像不存在")
	}
	ct := strings.ToLower(strings.TrimSpace(strings.Split(storedCT, ";")[0]))
	if ct == "" {
		return ContentTypeFromImageExt(ext), nil
	}
	if !IsSafeAvatarContentType(ct) {
		return "", errorx.New(404, "头像不存在")
	}
	if ct == "image/jpg" {
		return "image/jpeg", nil
	}
	return ct, nil
}

// 危险扩展名：即使 allowed=* 也拒绝（防脚本/页面上传）。
var deniedExts = map[string]struct{}{
	"html": {}, "htm": {}, "shtml": {}, "xhtml": {},
	"js": {}, "mjs": {}, "cjs": {},
	"svg": {}, "svgz": {},
}

// ValidateUploadFileType 校验上传原始名与 Content-Type 是否在允许范围。
func ValidateUploadFileType(originalName, contentType, allowedCfg string) error {
	// 1. 必须提供 Content-Type，并拒绝危险 MIME
	ct := strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0]))
	if ct == "" {
		return errorx.New(400, "缺少 Content-Type")
	}
	if _, bad := deniedContentTypes[ct]; bad {
		return errorx.New(400, "不允许的文件 Content-Type")
	}
	// 2. 扩展名：危险扩展名一律拒绝；其余走白名单（* 仍拦危险扩展名）
	ext := ExtOfFilename(originalName)
	if ext == "" {
		return errorx.New(400, "文件缺少扩展名")
	}
	if _, bad := deniedExts[ext]; bad {
		return errorx.New(400, "不允许上传该文件类型")
	}
	allowAll, set := ParseAllowedExtensions(allowedCfg)
	if !allowAll {
		if _, ok := set[ext]; !ok {
			return errorx.New(400, "不允许上传该文件类型")
		}
	}
	return nil
}

// ValidateAvatarUpload 头像上传额外限制为位图扩展名。
func ValidateAvatarUpload(originalName, contentType string) error {
	ext := ExtOfFilename(originalName)
	if !IsAvatarImageExt(ext) {
		return errorx.New(400, "头像仅支持 jpg/png/gif/webp/bmp")
	}
	ct := strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0]))
	if ct != "" && !IsSafeAvatarContentType(ct) {
		return errorx.New(400, "头像 Content-Type 须为图片类型")
	}
	return nil
}

// ValidateAllowedExtensionsConfig 校验存储配置项格式；禁止 * 放开全部扩展名。
func ValidateAllowedExtensionsConfig(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return errorx.New(400, "允许的文件类型不能为空")
	}
	allowAll, set := ParseAllowedExtensions(raw)
	if allowAll {
		return errorx.New(400, "不允许使用 * 放开全部扩展名")
	}
	if len(set) == 0 {
		return errorx.New(400, "允许的文件类型无效")
	}
	for ext := range set {
		for _, r := range ext {
			if (r < 'a' || r > 'z') && (r < '0' || r > '9') {
				return errorx.New(400, "扩展名仅允许字母与数字："+ext)
			}
		}
		if len(ext) > 16 {
			return errorx.New(400, "扩展名过长："+ext)
		}
	}
	return nil
}
