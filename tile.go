package tileasm

type Tile struct {
	ID     string `json:"id"`
	Bounds Rect   `json:"bounds"`
	Pixels []byte `json:"pixels"`
}

func (t Tile) Clone() Tile {
	t.Pixels = append([]byte(nil), t.Pixels...)
	return t
}

type Request struct {
	Canvas  Size     `json:"canvas"`
	TileIDs []string `json:"tile_ids"`
}

func (r Request) Clone() Request {
	r.TileIDs = append([]string(nil), r.TileIDs...)
	return r
}

type Image struct {
	Size   Size   `json:"size"`
	Pixels []byte `json:"pixels"`
}

func (i Image) Clone() Image {
	i.Pixels = append([]byte(nil), i.Pixels...)
	return i
}
