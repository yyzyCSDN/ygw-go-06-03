package tileasm

import "errors"

var (
	ErrInvalidTile    = errors.New("invalid image tile")
	ErrTileNotFound   = errors.New("image tile not found")
	ErrDuplicateTile  = errors.New("duplicate image tile")
	ErrTileOverlap    = errors.New("image tiles overlap")
	ErrCanvasGap      = errors.New("image tiles leave a canvas gap")
	ErrInvalidRequest = errors.New("invalid assembly request")
)
