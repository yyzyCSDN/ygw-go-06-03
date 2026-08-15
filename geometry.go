package tileasm

type Size struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

func (s Size) Area() int { return s.Width * s.Height }

func (s Size) Valid() bool {
	return s.Width > 0 && s.Height > 0 && s.Width <= 4096 && s.Height <= 4096
}

type Rect struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

func (r Rect) Area() int { return r.Width * r.Height }

func (r Rect) Valid() bool { return r.X >= 0 && r.Y >= 0 && r.Width > 0 && r.Height > 0 }

func (r Rect) Within(size Size) bool {
	return r.Valid() && r.X+r.Width <= size.Width && r.Y+r.Height <= size.Height
}

func (r Rect) Intersects(other Rect) bool {
	return r.X < other.X+other.Width && other.X < r.X+r.Width && r.Y < other.Y+other.Height && other.Y < r.Y+r.Height
}
