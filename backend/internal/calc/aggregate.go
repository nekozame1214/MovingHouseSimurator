package calc

// Calculate は5カテゴリすべてを計算し、中心値・レンジを集約する。
// REST APIハンドラから呼ばれる唯一のエントリーポイント。
func Calculate(in Input) (Result, error) {
	newRes, err := NewResidenceCost(in)
	if err != nil {
		return Result{}, err
	}
	oldRes, err := OldResidenceCost(in)
	if err != nil {
		return Result{}, err
	}
	moving, err := HouseholdMovingCost(in)
	if err != nil {
		return Result{}, err
	}
	furn, err := FurnitureCost(in)
	if err != nil {
		return Result{}, err
	}
	infra, err := InfrastructureCost(in)
	if err != nil {
		return Result{}, err
	}

	result := Result{
		NewResidence:     newRes,
		OldResidence:     oldRes,
		HouseholdMoving:  moving.CategoryResult,
		Furniture:        furn,
		Infrastructure:   infra,
		EstimateMode:     moving.Mode,
		LoadPoints:       moving.LoadPoints,
		HeavyLoadWarning: moving.HeavyLoadWarning,
	}

	// カテゴリ内で丸め済みの整数同士の加算のみのため、ここでは追加の丸めをしない。
	for _, c := range []CategoryResult{newRes, oldRes, moving.CategoryResult, furn, infra} {
		result.Center += c.Center()
		rng := c.Range()
		result.Range.Min += rng.Min
		result.Range.Max += rng.Max
	}
	return result, nil
}
