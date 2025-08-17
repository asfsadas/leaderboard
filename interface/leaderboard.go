package _interface

import (
	"context"

	"leaderboard/structure"
)

type LeaderboardService interface {
	// UpdateScore 更新玩家分数
	UpdateScore(ctx context.Context, playerId string, score int64, timestamp int64) error
	// GetPlayerRank 获取玩家当前排名
	GetPlayerRank(ctx context.Context, playerId string) (*structure.RankInfo, error)
	// GetTopN 获取排行榜前N名
	GetTopN(ctx context.Context, n int64) ([]*structure.RankInfo, error)
	// GetPlayerRankRange 获取玩家周边排名
	GetPlayerRankRange(ctx context.Context, playerId string, rangeSize int64) ([]*structure.RankInfo, error)
}
