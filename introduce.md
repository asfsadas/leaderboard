# Redis排行榜系统 

## 概述
**一个基础的排行榜系统，包含以下功能：**
1.	支持更新玩家积分。
2.	查询玩家当前排名。
3.	获取前 N 名玩家的分数和名次。
4.	查询自己名次前后共 N 名玩家的分数和名次。

**排名规则如下：**
1.	分数从高到低进行排序。
2.	如果多位玩家分数相同 ，则先得到该分数的玩家排在前面。


## 项目结构

```
leaderboard/
├── go.mod                    # Go模块文件
├── README.md                 # 说明
├── introduce.md           # 说明（本文件）
├── interface/                # 接口定义
│   └── leaderboard.go       # LeaderboardService接口
├── structure/                # 数据结构
│   └── leaderboard.go       # RankInfo结构体
├── service/                  # 实现
│   └── leaderboard.go       # LeaderboardService实现
└── cmd/                      # 示例和可执行程序
    └── redis_example.go     # 示例
```
