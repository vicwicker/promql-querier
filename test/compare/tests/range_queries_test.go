// SPDX-FileCopyrightText: Contributors to the Gardener project
// SPDX-License-Identifier: Apache-2.0

//go:build compare

package compare_test

import "testing"

func TestRangeQueries(t *testing.T) {
	var (
		tenHoursMs int64 = 10 * 60 * 60 * 1000

		start = s.harness.EvalTimeMs - tenHoursMs
		end   = s.harness.EvalTimeMs
		step  = 100
	)

	queries := []struct {
		name  string
		query string
	}{
		{name: "selector with virtual filter", query: `container_memory_working_set_bytes{env="prod"}`},
		{name: "aggregation over rate", query: `sum by (env) (rate(container_cpu_usage_seconds_total[5m]))`},
		{name: "binary arithmetic", query: `sum by (env) (container_memory_working_set_bytes) / count by (env) (container_memory_working_set_bytes)`},
		{name: "subquery pushdown fetched as instant", query: `rate(count(container_cpu_usage_seconds_total)[5m:])`},
		{name: "delta from range start via @ start()", query: `container_memory_working_set_bytes - container_memory_working_set_bytes @ start()`},
		{name: "delta from range start via @ end()", query: `container_memory_working_set_bytes - container_memory_working_set_bytes @ end()`},
		{name: "start scalar builtin", query: `container_memory_working_set_bytes - start()`},
		{name: "end scalar builtin", query: `end() - container_memory_working_set_bytes`},
		{name: "step scalar builtin", query: `container_memory_working_set_bytes * 0 + step()`},
		{name: "range scalar builtin", query: `container_memory_working_set_bytes * 0 + range()`},
		{name: "start pinned selector inside pushed down subquery", query: `max_over_time(sum(container_memory_working_set_bytes @ start())[5m:1m])`},
		{name: "end pinned selector inside pushed down subquery", query: `max_over_time(sum(container_memory_working_set_bytes @ end())[5m:1m])`},
		{name: "start pinned matrix inside pushed down subquery", query: `max_over_time(sum(rate(container_cpu_usage_seconds_total[5m] @ start()))[5m:1m])`},
		{name: "end pinned matrix inside pushed down subquery", query: `max_over_time(sum(rate(container_cpu_usage_seconds_total[5m] @ end()))[5m:1m])`},
		{name: "step builtin inside pushed down subquery", query: `max_over_time(sum(container_memory_working_set_bytes * 0 + step())[5m:1m])`},
		{name: "start builtin inside pushed down subquery", query: `max_over_time(sum(container_memory_working_set_bytes * 0 + start())[5m:1m])`},
		{name: "end builtin inside pushed down subquery", query: `max_over_time(sum(container_memory_working_set_bytes * 0 + end())[5m:1m])`},
		{name: "range builtin inside pushed down subquery", query: `max_over_time(sum(container_memory_working_set_bytes * 0 + range())[5m:1m])`},
		{name: "step in matrix range inside pushed down subquery", query: `max_over_time(sum(rate(container_cpu_usage_seconds_total[step()*3]))[5m:1m])`},
		{name: "step in subquery range of pushed down subquery", query: `max_over_time(sum(container_memory_working_set_bytes)[step()*3:])`},
		{name: "step in subquery step of pushed down subquery", query: `max_over_time(sum(container_memory_working_set_bytes)[10m:step()])`},
		{name: "pinned aggregation", query: `sum(container_memory_working_set_bytes @ start())`},
		{name: "pinned function under an unpinned subquery", query: `max_over_time(sum(rate(container_cpu_usage_seconds_total[5m] @ start()))[1h:])`},
		{name: "absent of a pinned selector", query: `absent(nonexistent_metric @ start())`},
		{name: "pinned and unpinned sides of a binary expression", query: `count(container_memory_working_set_bytes @ end()) - count(container_memory_working_set_bytes)`},
		{name: "pinned subquery body", query: `max_over_time((container_memory_working_set_bytes @ start())[30m:])`},
		{name: "offset on an outer subquery reaches the pushed down inner subquery", query: `max_over_time(rate(count(container_cpu_usage_seconds_total)[5m:])[1h:] offset 1d)`},
		{name: "@ on an outer subquery reaches the pushed down inner subquery", query: `max_over_time(rate(count(container_cpu_usage_seconds_total)[5m:])[1h:] @ start() offset 2h)`},
		{name: "pinned inner subquery inside an unpinned outer subquery", query: `max_over_time(rate(count(container_cpu_usage_seconds_total)[5m:] @ start())[1h:])`},
	}

	for _, tc := range queries {
		t.Run(tc.name, func(t *testing.T) {
			s.comparator.CompareQueryRange(t, tc.query, start, end, step)
		})
	}
}

func TestRangeQueryRangeWithSubSecond(t *testing.T) {
	var (
		start = s.harness.EvalTimeMs - 601500
		end   = s.harness.EvalTimeMs
		step  = 100
	)

	s.comparator.CompareQueryRange(t, `container_memory_working_set_bytes * 0 + range()`, start, end, step)
}

func TestRangeQueryStepIsZeroWhenStartEqualsEnd(t *testing.T) {
	var (
		start = s.harness.EvalTimeMs
		end   = s.harness.EvalTimeMs
		step  = 100
	)

	s.comparator.CompareQueryRange(t, `container_memory_working_set_bytes * 0 + step()`, start, end, step)
}

func TestRangeQueryStepInDurationIsKeptWhenStartEqualsEnd(t *testing.T) {
	var (
		start = s.harness.EvalTimeMs
		end   = s.harness.EvalTimeMs
		step  = 100
	)

	s.comparator.CompareQueryRange(t, `max_over_time(sum(rate(container_cpu_usage_seconds_total[step()*3]))[5m:1m])`, start, end, step)
}
