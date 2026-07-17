package scheduler

import (
	"database/sql"
	"log"
	"time"

	"github.com/mfb27/no-peek/db"
)

type Config struct {
	Interval  time.Duration
	BatchSize int
}

func Start(database *sql.DB, cfg Config) func() {
	ticker := time.NewTicker(cfg.Interval)
	quit := make(chan struct{})

	go func() {
		for {
			select {
			case <-ticker.C:
				revealBatch(database, cfg.BatchSize)
			case <-quit:
				ticker.Stop()
				return
			}
		}
	}()

	return func() { close(quit) }
}

func revealBatch(database *sql.DB, batchSize int) {
	questions, err := db.GetRevealableQuestions(database, batchSize)
	if err != nil {
		log.Printf("scheduler: error fetching questions: %v", err)
		return
	}

	for _, q := range questions {
		now := time.Now()
		if err := db.UpdateQuestionStatus(database, q.ID, "revealed", now); err != nil {
			log.Printf("scheduler: error revealing question %d: %v", q.ID, err)
			continue
		}
		log.Printf("scheduler: revealed question %d (title: %s)", q.ID, q.Title)
	}
}
