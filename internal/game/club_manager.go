package game

import (
	"context"

	"github.com/nano-ecosystem/nano/component"
	"github.com/nano-ecosystem/nano/scheduler"
	"github.com/nano-ecosystem/nano/session"
	"github.com/nano-ecosystem/nanoserver/db"
	"github.com/nano-ecosystem/nanoserver/protocol"
)

type ClubManager struct {
	component.Base
}

func (c *ClubManager) ApplyClub(ctx context.Context, s *session.Session, payload *protocol.ApplyClubRequest) error {
	uid := s.UID()
	logger.Debugf("玩家申请加入俱乐部，UID=%d，俱乐部ID=%d", uid, payload.ClubId)
	scheduler.Async(ctx, func(_ context.Context) (struct{}, error) {
		return struct{}{}, db.ApplyClub(uid, payload.ClubId)
	}).Then(func(_ struct{}, err error) error {
		if err != nil {
			return s.Respond(ctx, &protocol.ErrorResponse{
				Code:  -1,
				Error: err.Error(),
			})
		}
		return s.Respond(ctx, &protocol.SuccessResponse)
	})
	return nil
}
