package timeline

import (
	"testing"
	"time"

	"github.com/ops/cronchecker/pkg/task"
)

func spikeExecution(name string, minute int, host, resource string) task.Execution {
	start := time.Date(2024, 6, 15, 0, minute, 0, 0, time.UTC)
	return task.Execution{Task: task.Task{Name: name}, Start: start, Host: host, Resource: resource}
}

func TestDetectSpikes_CrossingWindowBoundaryIsOneEvent(t *testing.T) {
	exs := []task.Execution{
		spikeExecution("a", 4, "worker", ""), spikeExecution("b", 5, "worker", ""),
		spikeExecution("c", 6, "worker", ""), spikeExecution("d", 7, "worker", ""),
	}
	spikes := DetectSpikes(exs, 5*time.Minute, 3)
	if len(spikes) != 1 || spikes[0].Count != 4 {
		t.Fatalf("want one four-execution spike, got %#v", spikes)
	}
}

func TestDetectSpikes_SeparatedBurstsRemainSeparate(t *testing.T) {
	var exs []task.Execution
	for _, minute := range []int{0, 1, 2, 10, 11, 12} {
		exs = append(exs, spikeExecution("job", minute, "worker", ""))
	}
	spikes := DetectSpikes(exs, 5*time.Minute, 3)
	if len(spikes) != 2 || spikes[0].Count != 3 || spikes[1].Count != 3 {
		t.Fatalf("want two separate three-execution spikes, got %#v", spikes)
	}
}

func TestDetectSpikes_GroupsByHostAndResource(t *testing.T) {
	var exs []task.Execution
	for minute := 0; minute < 3; minute++ {
		exs = append(exs, spikeExecution("host-job", minute, "worker-a", ""))
		exs = append(exs, spikeExecution("resource-job", minute, "worker-"+string(rune('x'+minute)), "database"))
	}
	got := map[string]int{}
	for _, spike := range DetectSpikes(exs, 5*time.Minute, 3) {
		got[spike.HostOrResource] = spike.Count
	}
	if len(got) != 2 || got["host:worker-a"] != 3 || got["res:database"] != 3 {
		t.Fatalf("want independent host and resource spikes, got %#v", got)
	}
}
