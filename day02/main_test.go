package main

import (
	"testing"
)

func AssertEquals[D comparable](t *testing.T, expected D, actual D) {
	if expected != actual {
		t.Errorf("Actual value does not match expected value.\nExpected: %v\nActual:%v", expected, actual)
	}
}

func TestSolution1_obbvb(t *testing.T) {
	AssertEquals(t, 16, solve1("obbvb"))
}

func TestSolution1_roygbv(t *testing.T) {
	AssertEquals(t, 11, solve1("roygbv"))
}

func TestSolution1_vbgyor(t *testing.T) {
	AssertEquals(t, 30, solve1("vbgyor"))
}

func TestSolution1_vvvvvv(t *testing.T) {
	AssertEquals(t, 35, solve1("vvvvvv"))
}

func TestSolution2_rybryb(t *testing.T) {
	AssertEquals(t, 32, solve2("rybryb"))
}

func TestSolution2_vrvbvg(t *testing.T) {
	AssertEquals(t, 33, solve2("vrvbvg"))
}

func TestSolution2_groovyyoyo(t *testing.T) {
	AssertEquals(t, 55, solve2("groovyyoyo"))
}

func TestSolution2_roygbvroygbvroygbv(t *testing.T) {
	AssertEquals(t, 103, solve2("roygbvroygbvroygbv"))
}