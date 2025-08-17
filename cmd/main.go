package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"time"

	"leaderboard/service"

	"github.com/go-redis/redis/v8"
)

func main() {
	// 创建Redis客户端
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379", // Redis服务器地址
		Password: "",               // Redis密码（如果有）
		DB:       0,                // 使用默认数据库
	})

	// 创建排行榜服务
	lb := service.NewLeaderBoardService(rdb, "", 0, 1e8)

	// 创建上下文
	ctx := context.Background()

	// 测试Redis连接
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Printf("警告: 无法连接到Redis: %v", err)
		log.Println("请确保Redis服务器正在运行，或者修改连接配置")
		log.Println("继续运行程序以查看代码结构...")
	} else {
		log.Println("成功连接到Redis服务器")
	}

	fmt.Println("=== Redis排行榜系统演示 ===")

	// 清空排行榜（用于测试）
	if err := lb.ClearLeaderboard(ctx); err != nil {
		log.Printf("清空排行榜失败: %v", err)
	}

	// 模拟添加一些玩家数据
	now := time.Now().Unix()
	rand.NewSource(now)

	fmt.Println("1. 添加玩家数据:")

	// 添加玩家数据
	players := map[string]float64{
		"player1": 1000,
		"player2": 1500,
		"player3": 1200,
		"player4": 1500,
		"player5": 800,
		"player6": 2000,
		"player7": 900,
		"player8": 900,
		"player9": 2000,
	}

	for playerId, score := range players {
		if err := lb.UpdateScore(ctx, playerId, int64(score), now-rand.Int63n(10000)); err != nil {
			log.Printf("添加玩家数据失败: %v", err)
		} else {
			fmt.Printf("   添加玩家数据成功: %s, 分数: %.2f\n", playerId, score)
		}
	}
	fmt.Println("--------------------")

	fmt.Println("2. 排行榜前5名:")
	top5, err := lb.GetTopN(ctx, 5)
	if err != nil {
		log.Printf("获取前5名失败: %v", err)
	} else {
		for _, player := range top5 {
			fmt.Printf("   第%d名: %s (分数: %d)\n", player.Rank, player.PlayerId, player.Score)
		}
	}
	fmt.Println("--------------------")

	// 3. 查询特定玩家排名
	fmt.Println("3. 玩家排名查询:")
	playerRank, err := lb.GetPlayerRank(ctx, "player2")
	if err != nil {
		log.Printf("查询player2排名失败: %v", err)
	} else if playerRank != nil {
		fmt.Printf("   player2 当前排名: 第%d名 (分数: %d)\n", playerRank.Rank, playerRank.Score)
	}

	playerRank, err = lb.GetPlayerRank(ctx, "player5")
	if err != nil {
		log.Printf("查询player5排名失败: %v", err)
	} else if playerRank != nil {
		fmt.Printf("   player5 当前排名: 第%d名 (分数: %d)\n", playerRank.Rank, playerRank.Score)
	}
	fmt.Println()

	// 4. 获取玩家周边排名
	fmt.Println("4. player3 周边排名 (前后共3名):")
	range3, err := lb.GetPlayerRankRange(ctx, "player3", 3)
	if err != nil {
		log.Printf("获取player3周边排名失败: %v", err)
	} else {
		for _, player := range range3 {
			fmt.Printf("   第%d名: %s (分数: %d)\n", player.Rank, player.PlayerId, player.Score)
		}
	}
	fmt.Println("--------------------")

	// 5. 更新玩家分数
	fmt.Println("5. 更新 player5 分数从 800 到 1600:")
	if err := lb.UpdateScore(ctx, "player5", 1600, time.Now().Unix()); err != nil {
		log.Printf("更新player5分数失败: %v", err)
	} else {
		fmt.Println("   成功更新player5分数")

		// 重新查询排名
		playerRank, err = lb.GetPlayerRank(ctx, "player5")
		if err != nil {
			log.Printf("查询player5新排名失败: %v", err)
		} else if playerRank != nil {
			fmt.Printf("   player5 新排名: 第%d名 (分数: %d)\n", playerRank.Rank, playerRank.Score)
		}
	}
	fmt.Println("--------------------")

	// 6. 显示更新后的前5名
	fmt.Println("6. 更新后的排行榜前5名:")
	top5Updated, err := lb.GetTopN(ctx, 5)
	if err != nil {
		log.Printf("获取更新后前5名失败: %v", err)
	} else {
		for _, player := range top5Updated {
			fmt.Printf("   第%d名: %s (分数: %d)\n", player.Rank, player.PlayerId, player.Score)
		}
	}
	fmt.Println("--------------------")

	// 关闭Redis连接
	if err := rdb.Close(); err != nil {
		log.Printf("关闭Redis连接失败: %v", err)
	}
}
