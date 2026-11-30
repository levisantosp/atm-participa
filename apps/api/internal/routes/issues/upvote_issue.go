package issues

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/levisantosp/atm-participa/apps/api/ent/generated"
	"github.com/levisantosp/atm-participa/apps/api/ent/generated/upvote"
	"github.com/levisantosp/atm-participa/apps/api/internal/db"
	"github.com/levisantosp/atm-participa/apps/api/internal/dtos"
	"github.com/levisantosp/atm-participa/apps/api/internal/middlewares"
)

func UpvoteIssue(
	ctx context.Context,
	input *struct {
		IssueID int64 `path:"id"`
	},
) (*Output[dtos.Issue], error) {
	user := middlewares.MustGetUserFromContext(ctx)

	issue, err := db.WithTx(
		ctx,
		func(tx *generated.Tx) (*generated.Issue, error) {
			issue, err := tx.Issue.Get(ctx, input.IssueID)
			if err != nil {
				return nil, err
			}

			count, err := tx.Upvote.Delete().
				Where(upvote.UserIDEQ(user.ID), upvote.IssueIDEQ(issue.ID)).
				Exec(ctx)
			if err != nil {
				return nil, err
			}

			if count > 0 {
				return tx.Issue.UpdateOneID(issue.ID).AddUpvotes(-1).Save(ctx)
			}

			_, err = tx.Upvote.Create().
				SetUserID(user.ID).
				SetIssueID(issue.ID).
				Save(ctx)
			if err != nil {
				return nil, err
			}

			return tx.Issue.UpdateOneID(issue.ID).AddUpvotes(1).Save(ctx)
		},
	)
	if err != nil {
		if generated.IsNotFound(err) {
			return nil, huma.Error404NotFound("Ocorrência não encontrada")
		}

		return nil, err
	}

	return &Output[dtos.Issue]{
		Body: dtos.IssueFrom(issue),
	}, nil
}
