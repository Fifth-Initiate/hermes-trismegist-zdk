package bpp

type Program struct {
	StrictCalls bool
	Globals     map[string]Global
	Funcs       map[string]*Func
}

type Global struct {
	Name     string
	Values   []int64
	IsVector bool
}
type Func struct {
	Name   string
	Params []string
	Body   Stmt
}

type Stmt interface{ stmt() }
type Block []Stmt

func (Block) stmt() {}

type Return struct{ X Expr }

func (Return) stmt() {}

type ExprStmt struct{ X Expr }

func (ExprStmt) stmt() {}

type While struct {
	Cond Expr
	Body Stmt
}

func (While) stmt() {}

type If struct {
	Cond       Expr
	Then, Else Stmt
}

func (If) stmt() {}

type Auto struct{ Names []string }

func (Auto) stmt() {}

type Extrn struct{ Names []string }

func (Extrn) stmt() {}

type Expr interface{ expr() }
type Num struct{ V int64 }

func (Num) expr() {}

type Name struct{ S string }

func (Name) expr() {}

type Binary struct {
	Op   string
	L, R Expr
}

func (Binary) expr() {}

type Unary struct {
	Op string
	X  Expr
}

func (Unary) expr() {}

type Assign struct{ L, R Expr }

func (Assign) expr() {}

type Call struct {
	Fn   string
	Args []Expr
}

func (Call) expr() {}

type Index struct {
	X Expr
	I Expr
}

func (Index) expr() {}

type Post struct {
	Op string
	X  Expr
}

func (Post) expr() {}
