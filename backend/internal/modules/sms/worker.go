package sms

import (
	"log"
	"time"
)

type SMSWorker struct {
	service  *Service
	interval time.Duration
	stopCh   chan struct{}
}

func NewSMSWorker(service *Service, interval time.Duration) *SMSWorker {
	return &SMSWorker{
		service:  service,
		interval: interval,
		stopCh:   make(chan struct{}),
	}
}

func (w *SMSWorker) Start() {
	log.Println("SMS Worker started")
	go w.run()
}

func (w *SMSWorker) Stop() {
	log.Println("SMS Worker stopping...")
	close(w.stopCh)
}

func (w *SMSWorker) run() {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			w.processPending()
			w.processScheduled()
			w.processRetries()
		case <-w.stopCh:
			log.Println("SMS Worker stopped")
			return
		}
	}
}

func (w *SMSWorker) processPending() {
	if err := w.service.ProcessQueue(); err != nil {
		log.Printf("Error processing pending messages: %v", err)
	}
}

func (w *SMSWorker) processScheduled() {
	if err := w.service.ProcessScheduled(); err != nil {
		log.Printf("Error processing scheduled messages: %v", err)
	}
}

func (w *SMSWorker) processRetries() {
	if err := w.service.ProcessRetries(); err != nil {
		log.Printf("Error processing retries: %v", err)
	}
}
