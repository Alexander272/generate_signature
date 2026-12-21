package builder

import "fmt"

type BuilderService struct {
	defs  map[string]BrickDefinition
	order []string // порядок регистрации = порядок в палитре редактора
}

func NewBuilderService() (*BuilderService, error) {
	r := &BuilderService{defs: make(map[string]BrickDefinition)}
	for _, def := range defaultBricks() {
		if err := r.Register(def); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// Register добавляет кирпичик в реестр. Спецификация и рендер подаются одним
// BrickDefinition (см. *Def() в файлах кирпичиков), поэтому рассинхрон
// каталога и реестра невозможен по построению.
func (r *BuilderService) Register(def BrickDefinition) error {
	if def.Spec.Name == "" {
		return fmt.Errorf("brick: пустое имя в BrickSpec")
	}
	if def.Render == nil {
		return fmt.Errorf("brick %q: не задана функция рендера", def.Spec.Name)
	}
	if _, exists := r.defs[def.Spec.Name]; exists {
		return fmt.Errorf("brick %q: уже зарегистрирован", def.Spec.Name)
	}
	r.defs[def.Spec.Name] = def
	r.order = append(r.order, def.Spec.Name)
	return nil
}

// defaultBricks — единственный список стандартных кирпичиков.
// Порядок здесь задаёт порядок в палитре: сначала готовые блоки
// (LevelSimple), затем кирпичики конструктора (LevelAdvanced).
func defaultBricks() []BrickDefinition {
	return []BrickDefinition{
		identityCardDef(),
		numberedCardDef(),
		buttonGridCardDef(),
		twoColumnsDef(),
		textRowDef(),
		mutedRowDef(),
		boldRowDef(),
		kvRowDef(),
		logoRowDef(),
		bannerRowDef(),
		disclaimerRowDef(),
		spacerRowDef(),
	}
}

func (r *BuilderService) Get(name string) (BrickDefinition, bool) {
	d, ok := r.defs[name]
	return d, ok
}

// Specs возвращает спецификации в порядке регистрации (порядок палитры).
func (r *BuilderService) Specs() []BrickSpec {
	out := make([]BrickSpec, 0, len(r.order))
	for _, name := range r.order {
		out = append(out, r.defs[name].Spec)
	}
	return out
}
