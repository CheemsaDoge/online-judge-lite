package tasks

import (
	"context"
	"encoding/json"
	"time"

	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
)

const TypeJudgeSubmission = "submission:judge"

type JudgeSubmissionPayload struct {
	SubmissionID string `json:"submission_id"`
}

type Queue struct {
	client    *asynq.Client
	redisAddr string
}

func NewQueue(redisAddr string) *Queue {
	return &Queue{
		client:    asynq.NewClient(asynq.RedisClientOpt{Addr: redisAddr}),
		redisAddr: redisAddr,
	}
}

func (q *Queue) Close() error {
	return q.client.Close()
}

func (q *Queue) Ping(ctx context.Context) error {
	client := redis.NewClient(&redis.Options{Addr: q.redisAddr})
	defer client.Close()
	return client.Ping(ctx).Err()
}

func (q *Queue) EnqueueSubmission(ctx context.Context, submissionID string) error {
	payload, err := json.Marshal(JudgeSubmissionPayload{SubmissionID: submissionID})
	if err != nil {
		return err
	}
	task := asynq.NewTask(TypeJudgeSubmission, payload)
	_, err = q.client.EnqueueContext(ctx, task, asynq.MaxRetry(5), asynq.Timeout(15*time.Minute))
	return err
}
