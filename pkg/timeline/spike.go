package timeline

import (
	"sort"
	"time"

	"github.com/ops/cronchecker/pkg/task"
)

type SpikeEvent struct {
	Time           time.Time
	Window         time.Duration
	Count          int
	TaskNames      []string
	HostOrResource string
}

const DefaultSpikeWindow = 5 * time.Minute
const DefaultSpikeThreshold = 3

type SpikeDetector struct {
	Window    time.Duration
	Threshold int
}

func (sd SpikeDetector) defaults() SpikeDetector {
	if sd.Window <= 0 {
		sd.Window = DefaultSpikeWindow
	}
	if sd.Threshold <= 0 {
		sd.Threshold = DefaultSpikeThreshold
	}
	return sd
}

func DetectSpikes(exs []task.Execution, window time.Duration, threshold int) []SpikeEvent {
	sd := SpikeDetector{Window: window, Threshold: threshold}.defaults()

	groups := make(map[string][]task.Execution)
	for _, ex := range exs {
		if ex.Host != "" {
			key := "host:" + ex.Host
			groups[key] = append(groups[key], ex)
		}
		if ex.Resource != "" {
			key := "res:" + ex.Resource
			groups[key] = append(groups[key], ex)
		}
	}

	var spikes []SpikeEvent
	for key, group := range groups {
		sort.Slice(group, func(i, j int) bool {
			return group[i].Start.Before(group[j].Start)
		})

		type candidate struct {
			start int
			end   int
		}
		var candidates []candidate
		end := 0
		for start := range group {
			if end < start {
				end = start
			}
			windowEnd := group[start].Start.Add(sd.Window)
			for end < len(group) && !group[end].Start.After(windowEnd) {
				end++
			}
			if end-start >= sd.Threshold {
				candidates = append(candidates, candidate{start: start, end: end})
			}
		}

		appendCluster := func(start, end int) {
			names := make([]string, 0, end-start)
			seenNames := make(map[string]bool)
			for _, execution := range group[start:end] {
				if !seenNames[execution.Task.Name] {
					names = append(names, execution.Task.Name)
					seenNames[execution.Task.Name] = true
				}
			}
			spikes = append(spikes, SpikeEvent{
				Time:           group[start].Start,
				Window:         sd.Window,
				Count:          end - start,
				TaskNames:      names,
				HostOrResource: key,
			})
		}

		if len(candidates) == 0 {
			continue
		}
		clusterStart, clusterEnd := candidates[0].start, candidates[0].end
		for _, next := range candidates[1:] {
			if next.start < clusterEnd {
				if next.end > clusterEnd {
					clusterEnd = next.end
				}
				continue
			}
			appendCluster(clusterStart, clusterEnd)
			clusterStart, clusterEnd = next.start, next.end
		}
		appendCluster(clusterStart, clusterEnd)
	}

	sort.Slice(spikes, func(i, j int) bool {
		return spikes[i].Time.Before(spikes[j].Time)
	})
	return spikes
}
