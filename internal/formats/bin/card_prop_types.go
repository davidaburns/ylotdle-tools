package bin

import "fmt"

type CardType uint32

const (
	DefaultType             CardType = 0
	EffectType              CardType = 1
	FusionType              CardType = 2
	FusionEffectType        CardType = 3
	RitualType              CardType = 4
	RitualEffectType        CardType = 5
	ToonEffectType          CardType = 6
	SpiritEffectType        CardType = 7
	UnionEffectType         CardType = 8
	GeminiEffectType        CardType = 9
	TokenType               CardType = 10
	SpellType_              CardType = 13
	TrapType                CardType = 14
	TunerType               CardType = 15
	TunerEffectType         CardType = 16
	SynchroType             CardType = 17
	SynchroEffectType       CardType = 18
	SynchroTunerEffectType  CardType = 19
	DarkTunerEffectType     CardType = 20
	DarkSynchroEffectType   CardType = 21
	XyzType                 CardType = 22
	XyzEffectType           CardType = 23
	FlipEffectType          CardType = 24
	PendulumType            CardType = 25
	PendulumEffectType      CardType = 26
	EffectSpType            CardType = 27
	ToonEffectSpType        CardType = 28
	SpiritEffectSpType      CardType = 29
	TunerEffectSpType       CardType = 30
	DarkTunerEffectSpType   CardType = 31
	FlipTunerEffectType     CardType = 32
	PendulumTunerEffectType CardType = 33
	XyzPendulumEffectType   CardType = 34
	PendulumFlipEffectType  CardType = 35
	AnyNormalType           CardType = 37
	AnySynchroType          CardType = 38
	AnyXyzType              CardType = 39
	AnyTunerType            CardType = 40
	AnyFusionType           CardType = 41
	AnyRitualType           CardType = 42
	AnyPendulumType         CardType = 43
	AnyFlipType             CardType = 44
)

func (ct CardType) String() string {
	switch ct {
	case DefaultType: return "Default"
	case EffectType: return "Effect"
	case FusionType: return "Fusion"
	case FusionEffectType: return "FusionEffect"
	case RitualType: return "Ritual"
	case RitualEffectType: return "RitualEffect"
	case ToonEffectType: return "ToonEffect"
	case SpiritEffectType: return "SpiritEffect"
	case UnionEffectType: return "UnionEffect"
	case GeminiEffectType: return "GeminiEffect"
	case TokenType: return "Token"
	case SpellType_: return "Spell"
	case TrapType: return "Trap"
	case TunerType: return "Tuner"
	case TunerEffectType: return "TunerEffect"
	case SynchroType: return "Synchro"
	case SynchroEffectType: return "SynchroEffect"
	case SynchroTunerEffectType: return "SynchroTunerEffect"
	case DarkTunerEffectType: return "DarkTunerEffect"
	case DarkSynchroEffectType: return "DarkSynchroEffect"
	case XyzType: return "Xyz"
	case XyzEffectType: return "XyzEffect"
	case FlipEffectType: return "FlipEffect"
	case PendulumType: return "Pendulum"
	case PendulumEffectType: return "PendulumEffect"
	case EffectSpType: return "EffectSp"
	case ToonEffectSpType: return "ToonEffectSp"
	case SpiritEffectSpType: return "SpiritEffectSp"
	case TunerEffectSpType: return "TunerEffectSp"
	case DarkTunerEffectSpType: return "DarkTunerEffectSp"
	case FlipTunerEffectType: return "FlipTunerEffect"
	case PendulumTunerEffectType: return "PendulumTunerEffect"
	case XyzPendulumEffectType: return "XyzPendulumEffect"
	case PendulumFlipEffectType: return "PendulumFlipEffect"
	case AnyNormalType: return "AnyNormal"
	case AnySynchroType: return "AnySynchro"
	case AnyXyzType: return "AnyXyz"
	case AnyTunerType: return "AnyTuner"
	case AnyFusionType: return "AnyFusion"
	case AnyRitualType: return "AnyRitual"
	case AnyPendulumType: return "AnyPendulum"
	case AnyFlipType: return "AnyFlip"
	default:
		return fmt.Sprintf("???(%d)", uint32(ct))
	}
}

type CardAttribute uint32
const (
	UnknownAttribute CardAttribute = iota
	LighMonsterAttribute
	DarkMonsterAttribute
	WaterMonsterAttribute
	FireMonsterAttribute
	EarthMonsterAttribute
	WindMonsterAttribute
	DivineMonsterAttribute
	SpellAttribute
	TrapAttribute
)

func (ca CardAttribute) String() string {
	switch ca {
	case UnknownAttribute: return "UnknownAttribute"
	case LighMonsterAttribute: return "LightMonsterAttribute"
	case DarkMonsterAttribute: return "DarkMonsterAttribute"
	case WaterMonsterAttribute: return "WaterMonsterAttribute"
	case FireMonsterAttribute: return "FireMonsterAttribute"
	case EarthMonsterAttribute: return "EarthMonsterAttribute"
	case WindMonsterAttribute: return "WindMonsterAttribute"
	case DivineMonsterAttribute: return "DivineMonsterAttribute"
	case SpellAttribute: return "SpellAttribute"
	case TrapAttribute: return "TrapAttribute"
	default:
		return fmt.Sprintf("???(%d)", uint32(ca))
	}
}

type SpellType uint32
const (
	NormalSpell SpellType = iota
	CounterSpell
	FieldSpell
	EquipSpell
	ContinuousSpell
	QuickPlaySpell
	RitualSpell
)

func (sp SpellType) String() string {
	switch sp {
	case NormalSpell: return "NormalSpell"
	case CounterSpell: return "CounterSpell"
	case FieldSpell: return "FieldSpell"
	case EquipSpell: return "EquipSpell"
	case ContinuousSpell: return "ContinuousSpell"
	case QuickPlaySpell: return "QuickPlaySpell"
	case RitualSpell: return "RitualSpell"
	default:
		return fmt.Sprintf("???(%d)", uint32(sp))
	}
}

type MonsterType uint32
const (
	UnknownMonster MonsterType = iota
	DragonMonster
	ZombieMonster
	FiendMonster
	PyroMonster
	SeaSerpentMonster
	RockMonster
	MachineMonster
	FishMonster
	DinosaurMonster
	InsectMonster
	BeastMonster
	BeastWarriorMonster
	PlantMonster
	AquaMonster
	WarriorMonster
	WingedBeastMonster
	FairyMonster
	SpellcasterMonster
	ThunderMonster
	ReptileMonster
	PsychicMonster
	WyrmMonster
	DivineBeastMonster
	CreatorGodMonster
	SpellMonster
	TrapMonster
)

func (mt MonsterType) String() string {
	switch mt {
	case UnknownMonster: return "Unknown"
	case DragonMonster: return "Dragon"
	case ZombieMonster: return "Zombie"
	case FiendMonster: return "Fiend"
	case PyroMonster: return "Pyro"
	case SeaSerpentMonster: return "SeaSerpent"
	case RockMonster: return "Rock"
	case MachineMonster: return "Machine"
	case FishMonster: return "Fish"
	case DinosaurMonster: return "Dinosaur"
	case InsectMonster: return "Insect"
	case BeastMonster: return "Beast"
	case BeastWarriorMonster: return "Beast-Warrior"
	case PlantMonster: return "Plant"
	case AquaMonster: return "Aqua"
	case WarriorMonster: return "Warrior"
	case WingedBeastMonster: return "WingedBeast"
	case FairyMonster: return "Fairy"
	case SpellcasterMonster: return "Spellcaster"
	case ThunderMonster: return "Thunder"
	case ReptileMonster: return "Reptile"
	case PsychicMonster: return "Psychic"
	case WyrmMonster: return "Wyrm"
	case DivineBeastMonster: return "Divine-Beast"
	case CreatorGodMonster: return "CreatorGod"
	case SpellMonster: return "SpellMonster"
	case TrapMonster: return "Trap Monster"
	default:
		return fmt.Sprintf("???(%d)", uint32(mt))
	}
}