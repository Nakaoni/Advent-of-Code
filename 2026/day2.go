package main

import (
	"fmt"
	"strings"
)

const PATTERN = "roygbv"

type Day2 struct{}

// var instruction1 = "rybryb"
func (d Day2) arrange(baseInstruction string, baseLength int, c byte, sb *strings.Builder, count int) string {
	if count >= baseLength {
		return sb.String()
	}

	if sb == nil {
		sb = new(strings.Builder)
	}

	nbChar := strings.Count(baseInstruction, string(c))

	var newBaseSb strings.Builder
	if nbChar == 0 {
		newBaseSb.WriteString(baseInstruction)
	} else {
		for range nbChar {
			sb.WriteByte(c)
		}

		for i := range len(baseInstruction) {
			if c == baseInstruction[i] {
				count++
				continue;
			}
			newBaseSb.WriteByte(baseInstruction[i])
		}
	}

	indexNextChar := strings.IndexByte(PATTERN, c) - 1
	if  indexNextChar < 0 {
		indexNextChar = len(PATTERN) - 1
	}
	nextChar := PATTERN[indexNextChar]

	return d.arrange(newBaseSb.String(), baseLength, nextChar, sb, count)
}

var day2 Day2

func (d Day2) name() string {
	return "Day 2"
}

func (d Day2) run(puzzle any, part int) string {
	instructions := puzzle.(string)
	length := len(instructions)

	chain := getBigChain(length)

	if part == 2 {
		instructions = d.arrange(instructions, length, 'r', nil, 0)
		length = len(instructions)
	}

	ipos := 0
	cursor := 0
	for i, c := range chain {
		if i == 0 {
			continue
		}

		if ipos >= length {
			cursor = i - 1
			break
		}

		if byte(c) == instructions[ipos] {
			ipos++
		}
	}

	return fmt.Sprintf("%d", cursor)
}

func getBigChain(length int) string {
	var sb strings.Builder

	for range length * length {
		sb.WriteString(PATTERN)
	}

	return sb.String()
}

func (d Day2) inputs() any {
	return "brgvvbbrbvgbgbrggoogrrrgvborrbrrrogrvbgobrrrgrbgrbvgrvrrgbbbrgrvgbrgbbgoogbrgggrvrrrrrrvrbbogbbbvroovgrggvobrgbrorbogorbbbovoorogrrbgvrgrrroobrvrorrgggvbovbrbgrgbroovrogogrbgbvgoggvobgrvbvgoogroorgbrrvvrbgrgvovbgggvooorgrrvbbrbgbgbbrogogbovrrbborvrgogrogovrrbvrgrbggrrggggrbgbrvogbggrvgvrrbobrovgvbrvgbrobrrrrrbgrrbvrogrboogrorrbvbgrggrrbrrbborrrbgvgrbrgogvorrgbbgbgobvgrgbbggrrbrrbggrvgggvrovrroggrorrrvgrvovvvrrbbbrbrvbbvrrorgborbbgrggrbvvgvbbbgrbgoovvbgbvgogovrvrgggbggrorgggrrbboboobogrbbrrvgrbgbbvrbrogogbgrbbgvgorogbvgrgobvrvgooovrgovgrvgrgvbbbvggggrrrggoobvvvvrorvbgogrrbgbbrgvgrvbvggogbogvrrgrvobborvbrorborbrvgrrrroggggvggvgggbgbvbbrooggvgbbovrovrbrrroogobvobrvrggvgogororbggoobggbbooboovrvogorvvbggrbgrbrbgoggbbvrogoorogrgbbggorgbggggogbovrrgrbrobrgroobbggbgbrrgrrrbgbrgbbrvggrbvgroogrrrrrbbrgvgvgorovvvobbgoobovvrvgobroggbgbgbbbvrggbgorogogvrgggoboogvvvrrbbogorgrgrrorrrgrrrrvrgbrbbgrrgvggvogogbvororrrobggrrogovbbrobogbbovrrgrgvgrrrorvgbrbbgbgrvorrrbvoovrggbvbgrgvrorvobvgrrgvgrrovbrbgvbbobgrggogbborrrrbrrbbgogovrrrogoggrovrrgrrvgvggvgrobbobvoovrggo"
}
