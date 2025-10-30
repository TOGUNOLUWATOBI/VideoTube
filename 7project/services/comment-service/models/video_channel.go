package models

type VideoChannel struct {
	VideoTitle string `gorm:"primaryKey"`
	ChannelID  string
}
