package admin

import (
	"context"
	"log"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/levisantosp/atm-participa/apps/api/ent/generated"
	"github.com/levisantosp/atm-participa/apps/api/ent/generated/issue"
	"github.com/levisantosp/atm-participa/apps/api/internal/db"
	"github.com/levisantosp/atm-participa/apps/api/internal/dtos"
	"github.com/levisantosp/atm-participa/apps/api/internal/queue"
)

func UpdateIssueStatus(
	ctx context.Context,
	input *struct {
		ID   int64 `path:"id"`
		Body struct {
			Status issue.Status `json:"status" enum:"open,closed,in_review,completed"`
		}
	},
) (*Output[dtos.Issue], error) {
	issue, err := db.Client.Issue.UpdateOneID(input.ID).
		SetStatus(input.Body.Status).
		Save(ctx)
	if err != nil {
		if generated.IsNotFound(err) {
			return nil, huma.Error404NotFound("Ocorrência não encontrada")
		}

		return nil, err
	}

	go func() {
		ctx, cancel := context.WithTimeout(
			context.WithoutCancel(ctx),
			time.Minute,
		)
		defer cancel()

		if err := queue.ScheduleNotifyIssueStatus(
			ctx,
			issue.UserID,
			issue.ID,
			issue.Status,
		); err != nil {
			log.Println(err)
		}
	}()

	return &Output[dtos.Issue]{
		Body: dtos.IssueFrom(issue),
	}, nil
}
