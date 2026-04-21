package worker

import (
	"go-iot/main/internal/models"
	"log"
	"sync"
)

type Job struct {
	Reading models.Reading
}
type Worker struct {
	jobs    chan Job
	results chan Job
	svc     WorkerI
	wg      sync.WaitGroup
}
type WorkerI interface {
	Process(models.Reading) error
}

func NewWorkerPool(service WorkerI) *Worker {
	return &Worker{
		jobs:    make(chan Job, 200),
		results: make(chan Job, 200),
		svc:     service,
	}
}
func (w *Worker) Start(workers int) {
	log.Printf("Start processing data...")
	for i := range workers {
		w.wg.Go(func() {
			for job := range w.jobs {
				log.Printf("start worker %v, job %v", i, job.Reading)
				if err := w.svc.Process(job.Reading); err != nil {
					log.Printf("[worker %d] error: %v", i, err)
				}
				w.results <- job
			}

		})
	}
}

func (w *Worker) Submit(job Job) {
	log.Printf("Submit job to woker jobs")
	w.jobs <- job
}

func (w *Worker) Wait() {
	log.Printf("Wait result")
	defer close(w.results)
	w.wg.Wait()
	log.Printf("closing channel results")
}
func (w *Worker) Stop() {
	log.Printf("close job channel")
	close(w.jobs)
}
