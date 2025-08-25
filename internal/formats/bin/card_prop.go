package bin

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

type CardPropData struct{
	Props []CardProp
}

type CardProp struct {
	ID int16
	Attack int32
	Defense int32
	Type CardType
	Attribute CardAttribute
	Level byte
	SpellType SpellType
	MonsterType MonsterType
	PendulumScale1 byte
	PendulumScale2 byte
}

func ReadCardPropBin(path string) (*CardPropData, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to load CARD_Prop file: %v", err)
	}
	defer file.Close()

	reader := bufio.NewReader(file)
	props := make([]CardProp, 0)

	for {
		var a1 uint32
		var a2 uint32
		if err := binary.Read(reader, binary.LittleEndian, &a1); err != nil {
			if err == io.EOF {
				break
			}

			return nil, fmt.Errorf("failed to read first prop in CARD_Prop file: %v", err)
		}
		if err := binary.Read(reader, binary.LittleEndian, &a2); err != nil {
			if err == io.EOF {
				break
			}

			return nil, fmt.Errorf("failed to read second prop in CARD_Prop file: %v", err)
		}

		var first uint32
		var second uint32
		prop := CardProp{}

		first = (a1 << 18) | (((a1 & 0x7FC000) | (a1 >> 18)) >> 5);
		second = (((a2 & uint32(1)) | (a2 << 21)) & 0x80000001) |
			(((a2 & 0x7800) | (((a2 & 0x780) | ((a2 & 0x7E) << 10)) << 8)) << 6) |
			(((a2 & 0x38000) |
			(((a2 & 0x7C0000) | (((a2 & 0x7800000) | ((a2 >> 8) & 0x780000)) >> 9)) >> 8)) >> 1);

		prop.ID = parseCardID(first)
		prop.Attack = parseCardAttack(first)
		prop.Defense = parseCardDefense(first)
		prop.Type = parseCardType(second)
		prop.Attribute = parseCardAttribute(second)
		prop.Level = parseCardLevel(second)
		prop.SpellType = parseCardSpellType(second)
		prop.MonsterType = parseCardMonsterType(second)
		prop.PendulumScale1 = parseCardPendulumScale1(second)
		prop.PendulumScale2 = parseCardPendulumScale2(second)

		props = append(props, prop)
	}

	return &CardPropData{Props: props}, nil
}

func parseCardID(prop uint32) int16 {
	return int16((prop >> 18) & 0x3FFF);
}

func parseCardAttack(prop uint32) int32 {
	val := (prop >> 9) & 0x1FF
	if val == 511 {
		return -1
	}

	return  int32(val * 10)
}

func parseCardDefense(prop uint32) int32 {
	val := prop & 0x1FF
	if val == 511 {
		return -1
	}

	return int32(val * 10)
}

func parseCardType(prop uint32) CardType {
	return CardType((prop >> 25) & 0x3F)
}

func parseCardAttribute(prop uint32) CardAttribute {
	return CardAttribute((prop >> 21) & 0xF)
}

func parseCardLevel(prop uint32) byte {
	return byte((prop >> 17) & 0xF)
}

func parseCardSpellType(prop uint32) SpellType {
	return SpellType((prop >> 14) & 7)
}

func parseCardMonsterType(prop uint32) MonsterType {
	return MonsterType((prop >> 9) & 0x1F)
}

func parseCardPendulumScale1(prop uint32) byte {
	return byte((prop >> 1) & 0xF)
}

func parseCardPendulumScale2(prop uint32) byte {
	return byte((prop >> 5) & 0xF)
}