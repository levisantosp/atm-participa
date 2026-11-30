package queue

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	i "github.com/levisantosp/atm-participa/apps/api/ent/generated/issue"
	"github.com/levisantosp/atm-participa/apps/api/internal/db"
	"github.com/levisantosp/atm-participa/apps/api/internal/env"
	"github.com/levisantosp/atm-participa/pkg/infra/redis"
	"github.com/resend/resend-go/v4"
	"github.com/taskforcesh/bullmq-go"
	"github.com/taskforcesh/bullmq-go/redisbackend"
)

type notifyPayload struct {
	UserID  int64    `json:"userId"`
	IssueID int64    `json:"issueId"`
	Status  i.Status `json:"status"`
}

func ScheduleNotifyIssueStatus(
	ctx context.Context,
	userID, issueID int64,
	status i.Status,
) (err error) {
	back := redisbackend.New(redisbackend.Options{
		Client: redis.Client,
	})
	queue, err := bullmq.NewQueue("notify-issue-status", &bullmq.QueueOptions{
		Backend: back,
	})
	if err != nil {
		return err
	}

	defer func() {
		err = errors.Join(queue.Close())
	}()

	_, err = queue.Add(
		ctx,
		"notify-issue-status",
		notifyPayload{
			UserID:  userID,
			IssueID: issueID,
			Status:  status,
		},
		&bullmq.JobOptions{
			Attempts:         new(int64(10)),
			RemoveOnComplete: bullmq.RemoveAll(),
			Backoff: &bullmq.Backoff{
				Type:  bullmq.BackoffExponential,
				Delay: (5 * time.Second).Milliseconds(),
			},
		},
	)

	return err
}

func Notify(
	ctx context.Context,
	userID int64,
	issueID int64,
	status i.Status,
) error {
	user, err := db.Client.User.Get(ctx, userID)
	if err != nil {
		return err
	}

	issue, err := db.Client.Issue.Get(ctx, issueID)
	if err != nil {
		return err
	}

	client := resend.NewClient(env.Data.ResendAPIKey)

	msg := "está sendo analisada pela nossa equipe."

	switch status {
	case i.StatusClosed:
		msg = "não foi aprovada."
	case i.StatusOpen:
		msg = "foi reaberta e deve ser analisada novamente pela nossa equipe."
	case i.StatusCompleted:
		msg = "foi aprovada e o problema deverá ser resolvido em breve."
	}

	if _, err := client.Emails.SendWithContext(ctx, &resend.SendEmailRequest{
		To:      []string{user.Email},
		From:    fmt.Sprintf("Altamira Participa <%s>", env.Data.ResendEmail),
		Subject: "Ocorrência atualizada",
		Html: fmt.Sprintf(
			`
				<p>Olá, %s!</p>
				<p>Sua ocorrência <strong>%s</strong> %s</p>
				<p>Link: %s</p>
			`,
			user.DisplayName,
			issue.Title,
			msg,
			env.Data.WebURL+"/ocorrencias/"+strconv.FormatInt(issue.ID, 10),
		),
	}); err != nil {
		return err
	}

	return nil
}

func StartNotify(ctx context.Context) (err error) {
	back := redisbackend.New(redisbackend.Options{
		Client: redis.Client,
	})
	queue, err := bullmq.NewQueue("notify-issue-status", &bullmq.QueueOptions{
		Backend: back,
	})
	if err != nil {
		return err
	}

	defer func() {
		err = errors.Join(queue.Close())
	}()

	if err := queue.SetGlobalConcurrency(ctx, 5); err != nil {
		return err
	}

	if _, err := queue.RemoveJobScheduler(
		ctx,
		"notify-issue-status",
	); err != nil {
		return err
	}

	worker, err := bullmq.NewWorker(
		"notify-issue-status",
		func(ctx context.Context, job *bullmq.Job) (any, error) {
			var payload notifyPayload
			if err := job.DecodeData(&payload); err != nil {
				return nil, err
			}

			return nil, Notify(
				ctx,
				payload.UserID,
				payload.IssueID,
				payload.Status,
			)
		},
		&bullmq.WorkerOptions{
			Backend: back,
		},
	)
	if err != nil {
		return err
	}

	defer func() {
		err = errors.Join(err, worker.Close())
	}()

	return worker.Run(ctx)
}
