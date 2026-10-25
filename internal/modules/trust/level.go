package trust

// 等级约定：1 新用户；2/3 可由活动自动升级；4 只能人工授予。
const (
	MaxAutoLevel = 3
	MaxLevel     = 4
)

// autoThreshold 返回升到该等级所需的最小主题数 / 回复数（满足其一即可）。
func autoThreshold(level int) (topics, replies int64) {
	switch level {
	case 2:
		return 3, 10
	case 3:
		return 10, 50
	default:
		return -1, -1
	}
}

// ComputeLevel 按活动量计算自动可达的最高等级（不超过 MaxAutoLevel）。
func ComputeLevel(topics, replies int64) int {
	level := 1
	for lv := 2; lv <= MaxAutoLevel; lv++ {
		t, r := autoThreshold(lv)
		if t < 0 {
			break
		}
		if topics >= t || replies >= r {
			level = lv
		}
	}
	return level
}

// nextHint 返回下一级的门槛与还差多少；已达自动上限时返回 0。
func nextHint(level int, topics, replies int64) (next int, topicsTo, repliesTo int64) {
	next = level + 1
	if level >= MaxAutoLevel {
		return 0, 0, 0
	}
	t, r := autoThreshold(next)
	topicsTo, repliesTo = t-topics, r-replies
	if topicsTo < 0 {
		topicsTo = 0
	}
	if repliesTo < 0 {
		repliesTo = 0
	}
	return next, topicsTo, repliesTo
}
