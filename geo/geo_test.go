package geo_test

import (
	"5/geo"
	"testing"
)

func TestGetMyLocation(t *testing.T) {
	//arange - подготовка, expected результат, данные для функции
	city := "Moscow"
	expected := geo.GeoData{
		City: "Moscow",
	}
	//Act - выполняем функцию
	got, err := geo.GetMyLocation(city)

	//Assert - проверка результата с expected
	if err != nil {
		t.Error(err)
	}

	if got.City != expected.City {
		t.Errorf("Ожидалась %v, получиение %v", expected, got)
	}
}

func TestGetMyLocationNoCity(t *testing.T) {
	city := "Londofdnfxg"
	_, err := geo.GetMyLocation(city)
	if err != geo.ErrorNoCity {
		t.Errorf("Ожидалась %v, получиение %v", geo.ErrorNoCity, err)
	}
}
