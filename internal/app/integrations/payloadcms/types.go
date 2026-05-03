package payloadcms

type CaptionRoot struct {
	Type      string                   `json:"type"`
	Children  []map[string]interface{} `json:"children"`
	Direction *string                  `json:"direction"`
	Format    string                   `json:"format"`
	Indent    int                      `json:"indent"`
	Version   int                      `json:"version"`
}

type Caption struct {
	Root  CaptionRoot            `json:"root"`
	Extra map[string]interface{} `json:"-"` // unknown extra fields
}

type Media struct {
	ID           string   `json:"id"`
	Alt          string   `json:"alt"`
	Caption      *Caption `json:"caption"`
	UpdatedAt    string   `json:"updatedAt"`
	CreatedAt    string   `json:"createdAt"`
	URL          *string  `json:"url"`
	ThumbnailURL *string  `json:"thumbnailURL"`
	Filename     *string  `json:"filename"`
	MimeType     *string  `json:"mimeType"`
	FileSize     *int     `json:"filesize"`
	Width        *int     `json:"width"`
	Height       *int     `json:"height"`
	FocalX       *float64 `json:"focalX"`
	FocalY       *float64 `json:"focalY"`
}
