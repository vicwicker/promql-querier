// SPDX-FileCopyrightText: Contributors to the Gardener project
// SPDX-License-Identifier: Apache-2.0

package plan

import (
	"time"

	"github.com/prometheus/prometheus/promql/parser"
)

const noStepSubqueryInterval = time.Minute

func preprocess(expr parser.Expr) {
	parser.Inspect(expr, func(node parser.Node, _ []parser.Node) error {
		if n, ok := node.(*parser.SubqueryExpr); ok {
			setDefaultSubqueryStep(n)
		}
		return nil
	})
}

func setDefaultSubqueryStep(e *parser.SubqueryExpr) {
	if e.Step == 0 {
		e.Step = noStepSubqueryInterval
	}
}
