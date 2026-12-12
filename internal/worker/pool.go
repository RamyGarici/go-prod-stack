package worker

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/RamyGarici/go-prod-stack/internal/database"
)

type Pool struct {
	store *database.Store
	httpClient *http.Client
	concurrency int
	tickInterval time.Duration
	jobs chan database.Monitor
	wg sync.WaitGroup
}

func NewPool(store *database.Store, concurrency int, tickInterval time.Duration) *Pool {
    return &Pool{store: store, concurrency: concurrency, tickInterval: tickInterval, jobs: make(chan database.Monitor,100), httpClient: &http.Client{Timeout: 15 * time.Second}}
}


func (p *Pool) checkMonitor(ctx context.Context, m database.Monitor){
	checkCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
     req, err := http.NewRequestWithContext(checkCtx, http.MethodGet, m.URL,nil)
	 if err!=nil{
		if dbErr :=  p.store.OpenIncident(ctx, m.ID, err.Error()); dbErr!=nil{
			log.Printf("failed to open incident for monitor %d: %v", m.ID, dbErr)
		}
		return}
	resp, err := p.httpClient.Do(req)
	if err!=nil{
		if dbErr := p.store.OpenIncident(ctx, m.ID, err.Error()); dbErr != nil{
		log.Printf("failed to open incident for monitor %d: %v", m.ID, dbErr)
		}
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode>299{
		if dbErr := p.store.OpenIncident(ctx, m.ID, fmt.Sprintf("unexpected HTTP status: %d", resp.StatusCode)); dbErr != nil{
		log.Printf("failed to open incident for monitor %d: %v", m.ID, dbErr)
		
		}
		return
	}
	if dbErr := p.store.ResolveIncident(ctx, m.ID); dbErr != nil{
		log.Printf("failed to open incident for monitor %d: %v", m.ID, dbErr)
	}
	
}