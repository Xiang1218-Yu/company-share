# BUG_REPRO

## Bug 是什么

收藏模型的唯一索引只约束用户，没有同时约束指令；并发请求进入 Toggle 的读改写窗口后，关联约束与请求语义不一致。

## 如何触发

在含 Bug 的项目根目录执行下面的定向验证。该验证会构造题面中的最小触发条件，并检查最终可观察到的行为。

## 运行指令

```bash
go test ./internal/verification -race -run '^TestConcurrentFavoriteToggleKeepsOneRecordPerCommand$' -count=10
```

## 错误信息

当前含 Bug 环境会使目标测试失败，失败信息如下。

## 错误堆栈

```text
--- FAIL: TestConcurrentFavoriteToggleKeepsOneRecordPerCommand (0.00s)
    favorite_race_test.go:54: 并发收藏没有为不同指令保留独立关联: count=1

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:20 record not found
[0.111ms] [rows:0] SELECT * FROM `favorites` WHERE (user_id = "user-1" AND command_id = "cmd-2") AND `favorites`.`deleted_at` IS NULL ORDER BY `favorites`.`id` LIMIT 1

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:28 UNIQUE constraint failed: favorites.user_id
[0.301ms] [rows:0] INSERT INTO `favorites` (`id`,`created_at`,`updated_at`,`deleted_at`,`command_id`,`user_id`) VALUES ("873d691f-5513-4d80-adf1-a4dccae0117d","2026-08-21 11:59:33.7","2026-08-21 11:59:33.7",NULL,"cmd-2","user-1")
--- FAIL: TestConcurrentFavoriteToggleKeepsOneRecordPerCommand (0.00s)
    favorite_race_test.go:54: 并发收藏没有为不同指令保留独立关联: count=0

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:20 record not found
[0.100ms] [rows:0] SELECT * FROM `favorites` WHERE (user_id = "user-1" AND command_id = "cmd-2") AND `favorites`.`deleted_at` IS NULL ORDER BY `favorites`.`id` LIMIT 1

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:20 record not found
[0.188ms] [rows:0] SELECT * FROM `favorites` WHERE (user_id = "user-1" AND command_id = "cmd-1") AND `favorites`.`deleted_at` IS NULL ORDER BY `favorites`.`id` LIMIT 1

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:28 UNIQUE constraint failed: favorites.user_id
[0.226ms] [rows:0] INSERT INTO `favorites` (`id`,`created_at`,`updated_at`,`deleted_at`,`command_id`,`user_id`) VALUES ("7dbb1712-222a-4a61-9ff9-0c07d4d4de18","2026-08-21 11:59:33.703","2026-08-21 11:59:33.703",NULL,"cmd-2","user-1")

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:28 UNIQUE constraint failed: favorites.user_id
[0.252ms] [rows:0] INSERT INTO `favorites` (`id`,`created_at`,`updated_at`,`deleted_at`,`command_id`,`user_id`) VALUES ("e2500e07-c061-4b4f-b2ad-2d8df49b2525","2026-08-21 11:59:33.703","2026-08-21 11:59:33.703",NULL,"cmd-1","user-1")
--- FAIL: TestConcurrentFavoriteToggleKeepsOneRecordPerCommand (0.00s)
    favorite_race_test.go:54: 并发收藏没有为不同指令保留独立关联: count=0

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:20 record not found
[0.083ms] [rows:0] SELECT * FROM `favorites` WHERE (user_id = "user-1" AND command_id = "cmd-2") AND `favorites`.`deleted_at` IS NULL ORDER BY `favorites`.`id` LIMIT 1

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:20 record not found
[0.213ms] [rows:0] SELECT * FROM `favorites` WHERE (user_id = "user-1" AND command_id = "cmd-1") AND `favorites`.`deleted_at` IS NULL ORDER BY `favorites`.`id` LIMIT 1

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:28 UNIQUE constraint failed: favorites.user_id
[0.378ms] [rows:0] INSERT INTO `favorites` (`id`,`created_at`,`updated_at`,`deleted_at`,`command_id`,`user_id`) VALUES ("4438e092-4b0b-4a98-9083-c203a50ad0c7","2026-08-21 11:59:33.706","2026-08-21 11:59:33.706",NULL,"cmd-2","user-1")

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:28 UNIQUE constraint failed: favorites.user_id
[0.397ms] [rows:0] INSERT INTO `favorites` (`id`,`created_at`,`updated_at`,`deleted_at`,`command_id`,`user_id`) VALUES ("34d80178-2537-4e8f-98e5-3704ab1afb24","2026-08-21 11:59:33.706","2026-08-21 11:59:33.706",NULL,"cmd-1","user-1")
--- FAIL: TestConcurrentFavoriteToggleKeepsOneRecordPerCommand (0.00s)
    favorite_race_test.go:54: 并发收藏没有为不同指令保留独立关联: count=0

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:20 record not found
[0.075ms] [rows:0] SELECT * FROM `favorites` WHERE (user_id = "user-1" AND command_id = "cmd-1") AND `favorites`.`deleted_at` IS NULL ORDER BY `favorites`.`id` LIMIT 1

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:20 record not found
[0.097ms] [rows:0] SELECT * FROM `favorites` WHERE (user_id = "user-1" AND command_id = "cmd-2") AND `favorites`.`deleted_at` IS NULL ORDER BY `favorites`.`id` LIMIT 1

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:28 UNIQUE constraint failed: favorites.user_id
[0.141ms] [rows:0] INSERT INTO `favorites` (`id`,`created_at`,`updated_at`,`deleted_at`,`command_id`,`user_id`) VALUES ("18f04d4a-aaac-40a7-82f1-3c704b3c7bff","2026-08-21 11:59:33.709","2026-08-21 11:59:33.709",NULL,"cmd-1","user-1")

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:28 UNIQUE constraint failed: favorites.user_id
[0.275ms] [rows:0] INSERT INTO `favorites` (`id`,`created_at`,`updated_at`,`deleted_at`,`command_id`,`user_id`) VALUES ("83be94b1-dc4b-4495-8e0d-436801ff3038","2026-08-21 11:59:33.709","2026-08-21 11:59:33.709",NULL,"cmd-2","user-1")
--- FAIL: TestConcurrentFavoriteToggleKeepsOneRecordPerCommand (0.00s)
    favorite_race_test.go:54: 并发收藏没有为不同指令保留独立关联: count=0

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:20 record not found
[0.122ms] [rows:0] SELECT * FROM `favorites` WHERE (user_id = "user-1" AND command_id = "cmd-2") AND `favorites`.`deleted_at` IS NULL ORDER BY `favorites`.`id` LIMIT 1

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:20 record not found
[0.169ms] [rows:0] SELECT * FROM `favorites` WHERE (user_id = "user-1" AND command_id = "cmd-1") AND `favorites`.`deleted_at` IS NULL ORDER BY `favorites`.`id` LIMIT 1

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:28 UNIQUE constraint failed: favorites.user_id
[0.166ms] [rows:0] INSERT INTO `favorites` (`id`,`created_at`,`updated_at`,`deleted_at`,`command_id`,`user_id`) VALUES ("14d68d4e-e105-4942-8d5d-a031a867cb61","2026-08-21 11:59:33.712","2026-08-21 11:59:33.712",NULL,"cmd-2","user-1")

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:28 UNIQUE constraint failed: favorites.user_id
[0.347ms] [rows:0] INSERT INTO `favorites` (`id`,`created_at`,`updated_at`,`deleted_at`,`command_id`,`user_id`) VALUES ("676b5bbe-b134-4b4d-8aff-95429f84b980","2026-08-21 11:59:33.713","2026-08-21 11:59:33.713",NULL,"cmd-1","user-1")
--- FAIL: TestConcurrentFavoriteToggleKeepsOneRecordPerCommand (0.00s)
    favorite_race_test.go:54: 并发收藏没有为不同指令保留独立关联: count=0

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:20 record not found
[0.085ms] [rows:0] SELECT * FROM `favorites` WHERE (user_id = "user-1" AND command_id = "cmd-1") AND `favorites`.`deleted_at` IS NULL ORDER BY `favorites`.`id` LIMIT 1

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:20 record not found
[0.144ms] [rows:0] SELECT * FROM `favorites` WHERE (user_id = "user-1" AND command_id = "cmd-2") AND `favorites`.`deleted_at` IS NULL ORDER BY `favorites`.`id` LIMIT 1

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:28 UNIQUE constraint failed: favorites.user_id
[0.189ms] [rows:0] INSERT INTO `favorites` (`id`,`created_at`,`updated_at`,`deleted_at`,`command_id`,`user_id`) VALUES ("6781b6be-006d-404d-8a14-ad01d11143dd","2026-08-21 11:59:33.716","2026-08-21 11:59:33.716",NULL,"cmd-1","user-1")

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:28 UNIQUE constraint failed: favorites.user_id
[0.212ms] [rows:0] INSERT INTO `favorites` (`id`,`created_at`,`updated_at`,`deleted_at`,`command_id`,`user_id`) VALUES ("5dd8e986-c679-4776-b20f-6acbbb442f00","2026-08-21 11:59:33.716","2026-08-21 11:59:33.716",NULL,"cmd-2","user-1")
--- FAIL: TestConcurrentFavoriteToggleKeepsOneRecordPerCommand (0.00s)
    favorite_race_test.go:54: 并发收藏没有为不同指令保留独立关联: count=0

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:20 record not found
[0.091ms] [rows:0] SELECT * FROM `favorites` WHERE (user_id = "user-1" AND command_id = "cmd-1") AND `favorites`.`deleted_at` IS NULL ORDER BY `favorites`.`id` LIMIT 1

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:20 record not found
[0.141ms] [rows:0] SELECT * FROM `favorites` WHERE (user_id = "user-1" AND command_id = "cmd-2") AND `favorites`.`deleted_at` IS NULL ORDER BY `favorites`.`id` LIMIT 1

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:28 UNIQUE constraint failed: favorites.user_id
[0.175ms] [rows:0] INSERT INTO `favorites` (`id`,`created_at`,`updated_at`,`deleted_at`,`command_id`,`user_id`) VALUES ("e1a78cb2-b2e5-40fa-a25b-ec0a36b1e143","2026-08-21 11:59:33.719","2026-08-21 11:59:33.719",NULL,"cmd-1","user-1")

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:28 UNIQUE constraint failed: favorites.user_id
[0.311ms] [rows:0] INSERT INTO `favorites` (`id`,`created_at`,`updated_at`,`deleted_at`,`command_id`,`user_id`) VALUES ("c0da4512-0edd-46a7-8830-ddd5120357cd","2026-08-21 11:59:33.719","2026-08-21 11:59:33.719",NULL,"cmd-2","user-1")
--- FAIL: TestConcurrentFavoriteToggleKeepsOneRecordPerCommand (0.00s)
    favorite_race_test.go:54: 并发收藏没有为不同指令保留独立关联: count=0

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:20 record not found
[0.125ms] [rows:0] SELECT * FROM `favorites` WHERE (user_id = "user-1" AND command_id = "cmd-2") AND `favorites`.`deleted_at` IS NULL ORDER BY `favorites`.`id` LIMIT 1

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:20 record not found
[0.211ms] [rows:0] SELECT * FROM `favorites` WHERE (user_id = "user-1" AND command_id = "cmd-1") AND `favorites`.`deleted_at` IS NULL ORDER BY `favorites`.`id` LIMIT 1

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:28 UNIQUE constraint failed: favorites.user_id
[0.218ms] [rows:0] INSERT INTO `favorites` (`id`,`created_at`,`updated_at`,`deleted_at`,`command_id`,`user_id`) VALUES ("6935cf44-57e1-4281-a152-6f3904169af5","2026-08-21 11:59:33.722","2026-08-21 11:59:33.722",NULL,"cmd-2","user-1")

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:28 UNIQUE constraint failed: favorites.user_id
[0.303ms] [rows:0] INSERT INTO `favorites` (`id`,`created_at`,`updated_at`,`deleted_at`,`command_id`,`user_id`) VALUES ("2c16be8e-a5a0-4575-bbc3-b0efe39b2461","2026-08-21 11:59:33.722","2026-08-21 11:59:33.722",NULL,"cmd-1","user-1")
--- FAIL: TestConcurrentFavoriteToggleKeepsOneRecordPerCommand (0.00s)
    favorite_race_test.go:54: 并发收藏没有为不同指令保留独立关联: count=0

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:20 record not found
[0.100ms] [rows:0] SELECT * FROM `favorites` WHERE (user_id = "user-1" AND command_id = "cmd-2") AND `favorites`.`deleted_at` IS NULL ORDER BY `favorites`.`id` LIMIT 1

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:20 record not found
[0.167ms] [rows:0] SELECT * FROM `favorites` WHERE (user_id = "user-1" AND command_id = "cmd-1") AND `favorites`.`deleted_at` IS NULL ORDER BY `favorites`.`id` LIMIT 1

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:28 UNIQUE constraint failed: favorites.user_id
[0.172ms] [rows:0] INSERT INTO `favorites` (`id`,`created_at`,`updated_at`,`deleted_at`,`command_id`,`user_id`) VALUES ("8122ddf0-e9f5-4a26-ae84-f0356613bfdf","2026-08-21 11:59:33.725","2026-08-21 11:59:33.725",NULL,"cmd-2","user-1")

2026/08/21 11:59:33 /Users/tog/Desktop/code/go标注/我的go/2026-08-21/company-share__002/env/internal/repositories/favorite_repo.go:28 UNIQUE constraint failed: favorites.user_id
[0.270ms] [rows:0] INSERT INTO `favorites` (`id`,`created_at`,`updated_at`,`deleted_at`,`command_id`,`user_id`) VALUES ("04a5f5bb-9e2c-47dd-b751-49a3beb2ba58","2026-08-21 11:59:33.726","2026-08-21 11:59:33.726",NULL,"cmd-1","user-1")
--- FAIL: TestConcurrentFavoriteToggleKeepsOneRecordPerCommand (0.00s)
    favorite_race_test.go:54: 并发收藏没有为不同指令保留独立关联: count=0
FAIL
FAIL	company-share/internal/verification	0.794s
FAIL
```
