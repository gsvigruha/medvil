package economy

import (
	"medvil/model/artifacts"
	"medvil/model/navigation"
	"medvil/model/time"
)

const MineFieldUseTypeNone uint8 = 0
const MineFieldUseTypeStone uint8 = 1
const MineFieldUseTypeClay uint8 = 2
const MineFieldUseTypeIron uint8 = 3
const MineFieldUseTypeGold uint8 = 4

const MineTaskDurationStone = 24 * 60
const MineTaskQuantityStone = 2
const MineTaskDurationClay = 24 * 60
const MineTaskQuantityClay = 2
const MineTaskDurationIron = 24 * 90
const MineTaskQuantityIron = 2
const MineTaskDurationGold = 24 * 90
const MineTaskQuantityGold = 2

var stone = artifacts.GetArtifact("stone")
var clay = artifacts.GetArtifact("clay")
var iron = artifacts.GetArtifact("iron_ore")
var gold = artifacts.GetArtifact("gold_ore")

type MiningTask struct {
	TaskBase
	F        *navigation.Field
	Progress uint16
	UseType  uint8
}

func (t *MiningTask) Destination() navigation.Destination {
	return t.F
}

func (t *MiningTask) mine(a *artifacts.Artifact, q uint16) {
	if t.F.Deposit == nil {
		return
	}
	if t.F.Deposit.Q == artifacts.InfiniteQuantity {
		t.F.Terrain.Resources.Add(a, q)
	} else if q < t.F.Deposit.Q {
		t.F.Terrain.Resources.Add(a, q)
		t.F.Deposit.Q -= q
	} else {
		q = t.F.Deposit.Q
		t.F.Terrain.Resources.Add(a, q)
		t.F.Deposit = nil
	}
}

func (t *MiningTask) Complete(m navigation.IMap, tool bool) bool {
	t.Progress++
	switch t.UseType {
	case MineFieldUseTypeStone:
		if t.Progress >= MineTaskDurationStone {
			t.mine(stone, MineTaskQuantityStone)
			return true
		}
	case MineFieldUseTypeClay:
		if t.Progress >= MineTaskDurationClay {
			t.mine(clay, MineTaskQuantityClay)
			return true
		}
	case MineFieldUseTypeIron:
		if t.Progress >= MineTaskDurationIron {
			t.mine(iron, MineTaskQuantityIron)
			return true
		}
	case MineFieldUseTypeGold:
		if t.Progress >= MineTaskDurationGold {
			t.mine(gold, MineTaskQuantityGold)
			return true
		}
	}
	return false
}

func (t *MiningTask) Blocked() bool {
	return false
}

func (t *MiningTask) Name() string {
	return "mining"
}

func MiningTaskTag(f *navigation.Field, ut uint8) Tag {
	return SingleTag(uint16(ut), f.X, f.Y)
}

func (t *MiningTask) Tags() Tags {
	return MakeTags(MiningTaskTag(t.F, t.UseType))
}

func (t *MiningTask) Expired(Calendar *time.CalendarType) bool {
	return false
}

func (t *MiningTask) Motion() uint8 {
	return navigation.MotionMine
}

func (t *MiningTask) Description() string {
	if a := MineUseTypeArtifact(t.UseType); a != nil {
		return "Mine " + a.Name
	}
	return "Mine"
}

func MineUseTypeArtifact(useType uint8) *artifacts.Artifact {
	switch useType {
	case MineFieldUseTypeClay:
		return clay
	case MineFieldUseTypeGold:
		return gold
	case MineFieldUseTypeIron:
		return iron
	case MineFieldUseTypeStone:
		return stone
	}
	return nil
}
