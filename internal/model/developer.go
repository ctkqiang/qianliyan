package model

// Developer is the provenance card shared by `version`, `man` and the TUI
// help overlay. It intentionally mirrors the structure used by PwnCamera.
type Developer struct {
	Name         string `json:"name"`
	Organisation string `json:"organisation"`
	Email        string `json:"email"`
	Weixin       string `json:"weixin"`
	Version      string `json:"version"`
	ProjectUrl   string `json:"project_url"`
}
