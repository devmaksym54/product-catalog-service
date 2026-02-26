package commitplan

// Plan holds a collection of mutations to be applied atomically.
// Implementations (e.g. Spanner driver) apply all mutations in one transaction.
type Plan interface {
	Add(mutation interface{})
	Mutations() []interface{}
}

// Ensure Builder implements Plan.
var _ Plan = (*Builder)(nil)

// Builder builds a plan. Use New() to create.
type Builder struct {
	mutations []interface{}
}

// New creates an empty plan.
func New() *Builder {
	return &Builder{
		mutations: make([]interface{}, 0),
	}
}

// Add appends a mutation to the plan.
func (p *Builder) Add(mutation interface{}) {
	if mutation == nil {
		return
	}
	p.mutations = append(p.mutations, mutation)
}

// Mutations returns all mutations in the plan.
func (p *Builder) Mutations() []interface{} {
	return p.mutations
}
