package service

import (
	"context"
	"errors"
	"time"

	"github.com/go-redis/redis/v8"

	"leaderboard/structure"
)

const (
	// DefaultLeaderboardKey 默认redisKey
	DefaultLeaderboardKey = "leaderboard" // 默认排行榜key

	// DefaultTimeScale 时间精度基数，用于将时间戳转换为小数部分
	// 1e8 = 100,000,000，大于1年的秒数(31,536,000)，确保精度不丢失
	DefaultTimeScale = 1e8
)

// LeaderBoardService 排行榜服务
type LeaderBoardService struct {
	rdb             *redis.Client // Redis客户端
	leaderboardKey  string        // 排行榜key名称
	seasonEndTime   int64         // 赛季结束时间
	seasonTimeScale float64       // 赛季时间精度基数 10的n次方的整数，确保精度不丢失
}

// NewLeaderBoardService 指定redisKey 赛季结束时间 赛季时间跨度
func NewLeaderBoardService(rdb *redis.Client, key string, endTime, timeScale int64) *LeaderBoardService {
	if key == "" {
		key = DefaultLeaderboardKey
	}

	// endTime默认明年的第一秒
	if endTime == 0 {
		endTime = time.Date(time.Now().Year()+1, time.January, 1, 0, 0, 0, 0, time.Local).Unix()
	}

	// timeScale 应该是一个 刚好大于等于 timeScale的 10的n次方的整数，便于计算小数位的余数
	if timeScale <= 0 {
		timeScale = DefaultTimeScale
	} else {
		power := int64(1)
		for power < timeScale {
			power *= 10
		}
		timeScale = power
	}

	return &LeaderBoardService{
		rdb:             rdb,
		leaderboardKey:  key,
		seasonEndTime:   endTime,
		seasonTimeScale: float64(timeScale),
	}
}

// genScore 生成存储到Redis中的分数
// 该函数将原始分数和时间戳组合成一个浮点数分数，用于在排行榜中实现同分情况下按时间排序
// 分数构成：整数部分为原始分数，小数部分为距离赛季结束的时间差（秒）/ 时间缩放因子
// 这样可以确保相同分数时，先达到该分数的玩家排名更高
func (s *LeaderBoardService) genScore(score int64, timestamp int64) float64 {
	redisScore := float64(score) + float64(s.seasonEndTime-timestamp)/s.seasonTimeScale
	return redisScore
}

// parserScore 解析从Redis中获取的分数
// 将存储在Redis中的复合分数解析为原始分数和时间戳
// 通过分离整数部分和小数部分，还原出原始的游戏分数和达到该分数的时间
func (s *LeaderBoardService) parserScore(redisScore float64) (int64, int64) {
	score := int64(redisScore)
	timestamp := s.seasonEndTime - int64((redisScore-float64(score))*s.seasonTimeScale)
	return score, timestamp
}

// UpdateScore 更新玩家分数
// 使用ZADD命令，分数为正数，时间戳距离赛季末的秒数作为小数部分
func (s *LeaderBoardService) UpdateScore(ctx context.Context, playerId string, score int64, timestamp int64) error {
	_, err := s.rdb.ZAdd(ctx, s.leaderboardKey, &redis.Z{
		Score:  s.genScore(score, timestamp),
		Member: playerId,
	}).Result()

	return err
}

// GetPlayerRank 获取玩家当前排名
func (s *LeaderBoardService) GetPlayerRank(ctx context.Context, playerId string) (*structure.RankInfo, error) {
	// 使用ZREVRANK获取玩家排名（降序排名，从0开始）
	rank, err := s.rdb.ZRevRank(ctx, s.leaderboardKey, playerId).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			// 玩家不存在
			return nil, nil
		}
		return nil, err
	}

	// 使用ZSCORE获取玩家分数
	score, err := s.rdb.ZScore(ctx, s.leaderboardKey, playerId).Result()
	if err != nil {
		return nil, err
	}

	originalScore, timestamp := s.parserScore(score)
	return &structure.RankInfo{
		PlayerId:  playerId,
		Score:     originalScore,
		Rank:      rank + 1, // 排名从1开始
		Timestamp: timestamp,
	}, nil
}

// GetTopN 获取排行榜前N名
func (s *LeaderBoardService) GetTopN(ctx context.Context, n int64) ([]*structure.RankInfo, error) {
	if n <= 0 {
		return nil, nil
	}

	// 使用ZREVRANGE获取前N名（降序，从0开始）
	// WITHSCORES表示同时返回分数
	results, err := s.rdb.ZRevRangeWithScores(ctx, s.leaderboardKey, 0, n-1).Result()
	if err != nil {
		return nil, err
	}

	rankInfos := make([]*structure.RankInfo, 0, len(results))
	for i, result := range results {
		playerId := result.Member.(string)

		originalScore, timestamp := s.parserScore(result.Score)

		rankInfos = append(rankInfos, &structure.RankInfo{
			PlayerId:  playerId,
			Score:     originalScore,
			Rank:      int64(i) + 1, // 排名从1开始
			Timestamp: timestamp,
		})
	}

	return rankInfos, nil
}

// GetPlayerRankRange 获取玩家周边N名玩家（前后共N名）
func (s *LeaderBoardService) GetPlayerRankRange(ctx context.Context, playerId string, rangeSize int64) ([]*structure.RankInfo, error) {
	if rangeSize <= 0 {
		return nil, nil
	}

	// 首先获取玩家当前排名
	playerRank, err := s.GetPlayerRank(ctx, playerId)
	if err != nil {
		return nil, err
	}
	// 玩家不存在
	if playerRank == nil {
		return nil, nil
	}

	// 计算范围
	half := rangeSize / 2
	start := playerRank.Rank - 1 - half
	if start < 0 {
		start = 0
	}

	end := start + rangeSize - 1

	// 使用ZREVRANGE获取指定范围的玩家
	results, err := s.rdb.ZRevRangeWithScores(ctx, s.leaderboardKey, start, end).Result()
	if err != nil {
		return nil, err
	}

	rankInfos := make([]*structure.RankInfo, 0, len(results))
	for i, result := range results {
		playerIdRes := result.Member.(string)
		originalScore, timestamp := s.parserScore(result.Score)
		rankInfos = append(rankInfos, &structure.RankInfo{
			PlayerId:  playerIdRes,
			Score:     originalScore,
			Rank:      start + int64(i) + 1,
			Timestamp: timestamp,
		})
	}

	return rankInfos, nil
}

// GetPlayerScore 获取玩家分数（不包含排名）
func (s *LeaderBoardService) GetPlayerScore(ctx context.Context, playerId string) (int64, error) {
	score, err := s.rdb.ZScore(ctx, s.leaderboardKey, playerId).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return 0, nil
		}
		return 0, err
	}

	originalScore, _ := s.parserScore(score)

	return originalScore, nil
}

// ClearLeaderboard 清空排行榜
func (s *LeaderBoardService) ClearLeaderboard(ctx context.Context) error {
	return s.rdb.Del(ctx, s.leaderboardKey).Err()
}
