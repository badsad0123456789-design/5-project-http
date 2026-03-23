package weather_test

import (
	"5/geo"
	"5/weather"
	"strings"
	"testing"
)

func TestGetWeather(t *testing.T) {
	expected := "Moscow"
	geoData := geo.GeoData{
		City: expected,
	}
	format := 3
	result, err := weather.GetWeather(geoData, format)
	if err != nil {
		t.Errorf("Пришла ошибка%v", err)
	}
	if !strings.Contains(result, expected) {
		t.Errorf("Ожидалась %v, получиение %v", expected, result)
	}
}

var testCases = []struct {
	name   string
	format int
}{
	{name: "Big Format", format: 147},
	{name: "0 Format", format: 0},
	{name: "Minus Format", format: -1},
}

func TestGetWeatherWrongFormat(t *testing.T) {
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			expected := "Moscow"
			geoData := geo.GeoData{
				City: expected,
			}
			_, err := weather.GetWeather(geoData, tc.format)
			if err != weather.ErrorWrongFormat {
				t.Errorf("Ожидалась %v, получиение %v", weather.ErrorWrongFormat, err)
			}
		})
	}
}
