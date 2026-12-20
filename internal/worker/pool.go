package worker

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/RamyGarici/go-prod-stack/internal/database"
	"github.com/RamyGarici/go-prod-stack/internal/metrics"
)

type Pool struct {
	store        *database.Store
	httpClient   *http.Client
	concurrency  int
	tickInterval time.Duration
	jobs         chan database.Monitor
	wg           sync.WaitGroup
}

func NewPool(store *database.Store, concurrency int, tickInterval time.Duration) *Pool {
	return &Pool{store: store, concurrency: concurrency, tickInterval: tickInterval, jobs: make(chan database.Monitor, 100), httpClient: &http.Client{Timeout: 15 * time.Second}}
}

func (p *Pool) checkMonitor(ctx context.Context, m database.Monitor) {
	checkCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	start := time.Now()
	result := "down"
	defer func(){metrics.MonitorCheckDuration.Observe(time.Since(start).Seconds())
	 metrics.MonitorChecksTotal.WithLabelValues(result).Inc()}()
	req, err := http.NewRequestWithContext(checkCtx, http.MethodGet, m.URL, nil)
	if err != nil {
		if dbErr := p.store.OpenIncident(ctx, m.ID, err.Error()); dbErr != nil {
			log.Printf("failed to open incident for monitor %d: %v", m.ID, dbErr)
		}
		return
	}
	resp, err := p.httpClient.Do(req)
	if err != nil {
		if dbErr := p.store.OpenIncident(ctx, m.ID, err.Error()); dbErr != nil {
			log.Printf("failed to open incident for monitor %d: %v", m.ID, dbErr)
		}
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		if dbErr := p.store.OpenIncident(ctx, m.ID, fmt.Sprintf("unexpected HTTP status: %d", resp.StatusCode)); dbErr != nil {
			log.Printf("failed to open incident for monitor %d: %v", m.ID, dbErr)

		}
		return
	}
	result = "up"
	if dbErr := p.store.ResolveIncident(ctx, m.ID); dbErr != nil {
		log.Printf("failed to resolve incident for monitor %d: %v", m.ID, dbErr)
	}
	

}

func (p *Pool) Start(ctx context.Context) {
	for i := 0; i < p.concurrency; i++ {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			for m := range p.jobs {
				p.checkMonitor(ctx, m)
			}
		}()
	}
	ticker := time.NewTicker(p.tickInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			log.Println("shutting down worker pool...")
			close(p.jobs)
			p.wg.Wait()
			return
		case <-ticker.C:
			monitors, err := p.store.GetActiveMonitors(ctx)
			if err != nil {
				log.Printf("failed to fetch active monitors: %v", err)
				continue
			}
			for _, m := range monitors {
				select {
				case <-ctx.Done():
					log.Println("shutting down worker pool...")
					close(p.jobs)
					p.wg.Wait()
					return
				case p.jobs <- m:

				}
			}

		}

	}
}
