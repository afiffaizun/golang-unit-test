package main

import (
	"testing"
)


//Menguji fungsi Add
func TestAdd(t *testing.T) {
	result := Add(2, 3)
	expected := 5

	if result != expected {
		t.Errorf("Add(2, 3) = %d; want %d", result, expected)
	}
}


//Menguji fungsi Substract
func TestSubstract(t *testing.T) {
	result := Substract(4, 2)
	expected := 2

	if result != expected {
		t.Errorf("Substract(4, 2) = %d; want %d", result, expected)
	}
}

//Menguji fungsi Multiply
func TestMultiply(t *testing.T) {
	result := Multiply(3, 2)
	expected := 6

	if result != expected {
		t.Errorf("Multiply(3, 2) = %d; want %d", result, expected)
	}
}

//Menguji  fungsi DIvide
func TestDivide(t *testing.T) {
	result, err := Divide(6, 2)
	expected := 3

	if err != nil {
		t.Errorf("Divide(6, 2) = %d; want %d", result, expected)
	}

	if result != expected {
		t.Errorf("Divide(6, 2) = %d; want %d", result, expected)
	}
}