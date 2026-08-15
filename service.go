package tileasm

import "context"

type Service struct {
	assembler *Assembler
	cache     *ResultCache
}

func NewService(catalog Catalog) (*Service, error) {
	assembler, err := NewAssembler(catalog)
	if err != nil {
		return nil, err
	}
	return &Service{assembler: assembler, cache: NewResultCache()}, nil
}

func (s *Service) Assemble(ctx context.Context, request Request) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	key := CacheKey(request)
	if result, ok := s.cache.Get(key); ok {
		return result, nil
	}
	result := Result{}
	defer func() {
		s.cache.Put(key, result)
	}()
	result, err := s.assembler.Assemble(ctx, request)
	if err != nil {
		return Result{}, err
	}
	s.cache.Put(key, result)
	return result.Clone(), nil
}
