package game

import (
	"github.com/nano-ecosystem/nanoserver/protocol"

	"github.com/nano-ecosystem/nanoserver/db"
	"github.com/nano-ecosystem/nanoserver/pkg/async"

	"github.com/nano-ecosystem/nano/component"
	"github.com/nano-ecosystem/nano/session"
)

type ClubManager struct {
	component.Base
}

func (c *ClubManager) ApplyClub(s *session.Session, payload *protocol.ApplyClubRequest) error {
	mid := s.LastMid()
	logger.Debugf("玩家申请加入俱乐部，UID=%d，俱乐部ID=%d", s.UID(), payload.ClubId)
	async.Run(func() {
		if err := db.ApplyClub(s.UID(), payload.ClubId); err != nil {
			s.ResponseMID(mid, &protocol.ErrorResponse{
				Code:  -1,
				Error: err.Error(),
			})
		} else {
			s.ResponseMID(mid, &protocol.SuccessResponse)
		}
	})
	return nil
}
