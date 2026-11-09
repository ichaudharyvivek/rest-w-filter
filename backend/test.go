package main

import (
	"fmt"
	f "github.com/ichaudharyvivek/rest-w-filter/backend/pkg/filter"
)

func main() {
	// e := f.Cond{
	// 	Field: "riskScore",
	// 	Op:    f.OpEq,
	// 	Value: f.Int(7),
	// }

	e := f.And{
		Exprs: []f.Expr{
			f.Cond{
				Field: "riskScore",
				Op:    f.OpEq,
				Value: f.Int(7),
			},
			f.Or{
				Exprs: []f.Expr{
					f.Cond{
						Field: "criticality",
						Op:    f.OpGte,
						Value: f.Float(3.54),
					},
					f.Cond{
						Field: "owner",
						Op:    f.OpIn,
						Value: f.List{f.Str("alice"), f.Str("jason")},
					},
				},
			},
		},
	}

	fmt.Println(e)
}
