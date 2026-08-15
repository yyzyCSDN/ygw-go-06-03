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
	result, err := s.assembler.Assemble(ctx, request)
	if err != nil {
		// Failed or incomplete assemblies must never enter the success
		// cache, otherwise a retry of the same request is treated as a hit
		// and returns an empty result instead of re-running the assembler.
		return Result{}, err
	}
	s.cache.Put(key, result)
	return result.Clone(), nil
}
