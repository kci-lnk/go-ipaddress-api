package ipdata

import (
	"path/filepath"
	"reflect"
	"sync"
	"testing"
)

func TestLookupConcurrent(t *testing.T) {
	constructors := []struct {
		name string
		open func(string) (*IPData, error)
	}{
		{"New", New},
		{"NewWithCache", NewWithCache},
	}
	ips := []string{
		"201.79.41.68",
		"8.8.8.8",
		"114.114.114.114",
		"2001:4860:4860::8888",
		"2400:3200::1",
		"2606:4700:4700::1111",
	}

	for _, constructor := range constructors {
		t.Run(constructor.name, func(t *testing.T) {
			data, err := constructor.open(filepath.Join("..", "..", "ipdata"))
			if err != nil {
				t.Fatalf("open databases: %v", err)
			}
			t.Cleanup(data.v4.Close)
			t.Cleanup(data.v6.Close)

			expected := make(map[string]*LookupResult, len(ips))
			for _, ip := range ips {
				result, err := data.Lookup(ip)
				if err != nil || result == nil {
					t.Fatalf("serial Lookup(%q) = %v, %v", ip, result, err)
				}
				expected[ip] = result
			}

			const workersPerIP = 4
			const lookupsPerWorker = 64
			start := make(chan struct{})
			var workers sync.WaitGroup
			for _, ip := range ips {
				for range workersPerIP {
					workers.Add(1)
					go func() {
						defer workers.Done()
						<-start
						for range lookupsPerWorker {
							result, err := data.Lookup(ip)
							if err != nil || result == nil {
								t.Errorf("concurrent Lookup(%q) = %v, %v", ip, result, err)
								return
							}
							if !reflect.DeepEqual(result, expected[ip]) {
								t.Errorf("concurrent Lookup(%q) = %#v, want %#v", ip, result, expected[ip])
								return
							}
						}
					}()
				}
			}
			close(start)
			workers.Wait()
		})
	}
}
