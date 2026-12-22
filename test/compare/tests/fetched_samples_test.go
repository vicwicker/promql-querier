// SPDX-FileCopyrightText: Contributors to the Gardener project
// SPDX-License-Identifier: Apache-2.0

//go:build compare

package compare_test

import (
	"context"
	"testing"
	"time"

	promv1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/stretchr/testify/require"
)

// TestPinnedRangeQueryFetchesSingleEvaluation runs range queries over a
// long window against a querier with a low fetched samples limit. A pinned
// query fits, because it fetches one sample per series instead of one per
// step. The unpinned control query proves that the limit is low enough.
func TestPinnedRangeQueryFetchesSingleEvaluation(t *testing.T) {
	end := time.UnixMilli(s.harness.EvalTimeMs)
	window := promv1.Range{Start: end.Add(-10 * time.Hour), End: end, Step: 100 * time.Second}

	pinned := []string{
		`sum(container_memory_working_set_bytes @ start())`,
		`max_over_time(sum(rate(container_cpu_usage_seconds_total[5m] @ start()))[1h:])`,
		`rate(count(container_cpu_usage_seconds_total)[5m:] @ start())`,
		`max_over_time(rate(count(container_cpu_usage_seconds_total)[5m:] @ start())[1h:])`,
	}
	for _, query := range pinned {
		t.Run(query, func(t *testing.T) {
			_, _, _, err := s.limitedQuerier.QueryRange(context.Background(), query, window)
			require.NoError(t, err)
		})
	}

	t.Run("unpinned control query exceeds the limit", func(t *testing.T) {
		_, _, _, err := s.limitedQuerier.QueryRange(context.Background(), `sum(container_memory_working_set_bytes)`, window)
		require.ErrorContains(t, err, "fetched samples limit exceeded")
	})
}
