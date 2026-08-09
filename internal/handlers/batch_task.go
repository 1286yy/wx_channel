package handlers

import "strings"

const (
	batchOutputVideo = "video"
	batchOutputAudio = "audio"
)

// BatchTask 批量下载任务
type BatchTask struct {
	ID              string            `json:"id"`
	URL             string            `json:"url"`
	Title           string            `json:"title"`
	AuthorName      string            `json:"authorName,omitempty"` // 兼容旧格式
	Author          string            `json:"author,omitempty"`     // 新格式
	Headers         map[string]string `json:"headers,omitempty"`
	UserAgent       string            `json:"userAgent,omitempty"`
	SourceURL       string            `json:"sourceUrl,omitempty"`
	Key             string            `json:"key,omitempty"`             // 加密密钥（新方式，后端生成解密数组）
	DecryptorPrefix string            `json:"decryptorPrefix,omitempty"` // 解密前缀（旧方式，前端传递）
	PrefixLen       int               `json:"prefixLen,omitempty"`
	FileFormat      string            `json:"fileFormat,omitempty"`
	OutputMode      string            `json:"outputMode,omitempty"` // video / audio
	Status          string            `json:"status"`               // pending, downloading, done, failed
	Error           string            `json:"error,omitempty"`
	Progress        float64           `json:"progress,omitempty"`
	DownloadedMB    float64           `json:"downloadedMB,omitempty"`
	TotalMB         float64           `json:"totalMB,omitempty"`
	// 额外字段用于下载记录（批量下载JSON格式）
	Duration   string `json:"duration,omitempty"`   // 时长字符串，如 "00:22"
	SizeMB     string `json:"sizeMB,omitempty"`     // 大小字符串，如 "28.77MB"
	Cover      string `json:"cover,omitempty"`      // 封面URL（批量下载格式）
	Resolution string `json:"resolution,omitempty"` // 分辨率
	PageSource string `json:"pageSource,omitempty"` // 页面来源（batch_console/batch_feed/batch_home等）
	// 统计数据字段
	PlayCount    string `json:"playCount,omitempty"`    // 播放量（字符串格式）
	LikeCount    string `json:"likeCount,omitempty"`    // 点赞数（字符串格式）
	CommentCount string `json:"commentCount,omitempty"` // 评论数（字符串格式）
	FavCount     string `json:"favCount,omitempty"`     // 收藏数（字符串格式）
	ForwardCount string `json:"forwardCount,omitempty"` // 转发数（字符串格式）
	CreateTime   string `json:"createTime,omitempty"`   // 创建时间
	IPRegion     string `json:"ipRegion,omitempty"`     // IP所在地
	// 兼容数据库导出格式
	VideoURL     string `json:"videoUrl,omitempty"`   // 视频URL（数据库格式）
	CoverURL     string `json:"coverUrl,omitempty"`   // 封面URL（数据库格式）
	DecryptKey   string `json:"decryptKey,omitempty"` // 解密密钥（数据库格式）
	DurationMs   int64  `json:"durationMs,omitempty"` // 时长毫秒（数据库格式，字段名为duration但类型是int64）
	Size         int64  `json:"size,omitempty"`       // 大小字节（数据库格式）
	GopeedTaskID string `json:"-"`
	TempPath     string `json:"-"`
	FinalPath    string `json:"-"`
}

// GetAuthor 获取作者名称，兼容两种字段
func (t *BatchTask) GetAuthor() string {
	if t.Author != "" {
		return t.Author
	}
	return t.AuthorName
}

// GetURL 获取视频URL，兼容两种格式
func (t *BatchTask) GetURL() string {
	if t.URL != "" {
		return t.URL
	}
	return t.VideoURL
}

// GetKey 获取解密密钥，兼容两种格式
func (t *BatchTask) GetKey() string {
	if t.Key != "" {
		return t.Key
	}
	return t.DecryptKey
}

// GetCover 获取封面URL，兼容两种格式
func (t *BatchTask) GetCover() string {
	if t.Cover != "" {
		return t.Cover
	}
	return t.CoverURL
}

func normalizeBatchOutputMode(mode string) string {
	if strings.EqualFold(strings.TrimSpace(mode), batchOutputAudio) {
		return batchOutputAudio
	}
	return batchOutputVideo
}

func (t *BatchTask) IsAudioOnly() bool {
	return normalizeBatchOutputMode(t.OutputMode) == batchOutputAudio
}

func sanitizeBatchRecordIDSuffix(value string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z':
			return r
		case r >= 'A' && r <= 'Z':
			return r
		case r >= '0' && r <= '9':
			return r
		case r == '-', r == '_':
			return r
		default:
			return '_'
		}
	}, strings.TrimSpace(value))
}

// GetRecordID makes audio and different video qualities independently downloadable.
func (t *BatchTask) GetRecordID() string {
	if t.ID == "" {
		return ""
	}
	if t.IsAudioOnly() {
		return t.ID + "_audio"
	}
	if suffix := sanitizeBatchRecordIDSuffix(t.FileFormat); suffix != "" {
		return t.ID + "_" + suffix
	}
	return t.ID
}

func (t *BatchTask) GetOutputExtension() string {
	if t.IsAudioOnly() {
		return ".mp3"
	}
	return ".mp4"
}
