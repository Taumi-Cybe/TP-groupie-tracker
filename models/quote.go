package models

// Citation représente une citation / ressource
type Quote struct {
	ID        int    `json:"id"`
	Author    string `json:"author"`
	Text      string `json:"text"`
	Category  string `json:"category"`
	Favorite  bool   `json:"favorite"`
	ImagePath string `json:"imagePath"`
}
