package gmaps

import "testing"

func TestGmapJobSearchAreaFilterMatchesPlaceURLCoordinates(t *testing.T) {
	t.Parallel()

	job := NewGmapJob("", "en", "pizza", 1, false, "40.515137,28.64982", 13, WithSearchAreaFilter(40.515137, 28.64982, 8003))

	mudanyaURL := "https://www.google.com/maps/place/Yes+My+Pizza/data=!4m7!3m6!1s0x14ca7b81f29ee9ab:0x8959b78a54dde2d3!8m2!3d40.5152!4d28.65!16s%2Fg%2F11fplz4kxd"
	berlinURL := "https://www.google.com/maps/place/Pizzeria+da+Lionello/data=!4m7!3m6!1s0x47a8535ed8078e63:0x835d0120a0b389eb!8m2!3d52.5712624!4d13.409604!16s%2Fg%2F11q1vs2__s"

	if !job.isPlaceURLWithinSearchArea(mudanyaURL) {
		t.Fatal("expected Mudanya place URL to pass the search-area filter")
	}

	if job.isPlaceURLWithinSearchArea(berlinURL) {
		t.Fatal("expected Berlin place URL to be filtered out")
	}
}

func TestExtractCoordinatesFromMapsURLSupportsAtCoordinates(t *testing.T) {
	t.Parallel()

	lat, lon, ok := extractCoordinatesFromMapsURL("https://www.google.com/maps/place/Joe/@40.7546795,-73.9870291,17z/data=!4m7")
	if !ok {
		t.Fatal("expected coordinates to be extracted")
	}

	if lat != 40.7546795 || lon != -73.9870291 {
		t.Fatalf("unexpected coordinates: %f,%f", lat, lon)
	}
}
