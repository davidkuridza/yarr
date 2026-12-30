package tests

import (
	"reflect"
	"strings"
	"testing"

	"github.com/davidkuridza/yarr/src/storage"
	"github.com/davidkuridza/yarr/src/storage/model"
)

func TestSettingsDefaults(t *testing.T) {
	t.Parallel()

	dbtest(t, func(t *testing.T, s storage.Storage) {
		settings := s.GetSettings()
		defaults := model.SettingsDefault()

		if !reflect.DeepEqual(settings, defaults) {
			t.Errorf("expected defaults %+v, got %+v", defaults, settings)
		}
	})
}

func TestUpdateSettings(t *testing.T) {
	t.Parallel()

	dbtest(t, func(t *testing.T, s storage.Storage) {
		params := model.UpdateSettingsParams{
			ThemeName:     new("night"),
			FeedListWidth: new(400),
			RefreshRate:   new(int64(15)),
			ThemeSize:     new(1.2),
		}

		if ok := s.UpdateSettings(params); !ok {
			t.Fatal("UpdateSettings failed")
		}

		settings := s.GetSettings()

		if settings.ThemeName != "night" {
			t.Errorf("expected theme_name night, got %s", settings.ThemeName)
		}
		if settings.FeedListWidth != 400 {
			t.Errorf("expected feed_list_width 400, got %d", settings.FeedListWidth)
		}
		if settings.RefreshRate != 15 {
			t.Errorf("expected refresh_rate 15, got %d", settings.RefreshRate)
		}
		if settings.ThemeSize != 1.2 {
			t.Errorf("expected theme_size 1.2, got %v", settings.ThemeSize)
		}
	})
}

func TestGetSettings(t *testing.T) {
	t.Parallel()

	dbtest(t, func(t *testing.T, s storage.Storage) {
		s.UpdateSettings(model.UpdateSettingsParams{Language: new("fr")})

		settings := s.GetSettings()
		if settings.Language != "fr" {
			t.Errorf("expected fr, got %v", settings.Language)
		}
		if settings.ThemeName != "light" {
			t.Errorf("expected light, got %v", settings.ThemeName)
		}
	})
}

func TestUpdateSettingsKeepsOthers(t *testing.T) {
	t.Parallel()

	dbtest(t, func(t *testing.T, s storage.Storage) {
		s.UpdateSettings(model.UpdateSettingsParams{Language: new("fr")})
		s.UpdateSettings(model.UpdateSettingsParams{ThemeName: new("night")})

		settings := s.GetSettings()
		if settings.Language != "fr" || settings.ThemeName != "night" {
			t.Errorf("got language %q and theme %q; want fr and night", settings.Language, settings.ThemeName)
		}
	})
}

func TestSettingsExhaustive(t *testing.T) {
	t.Parallel()

	dbtest(t, func(t *testing.T, s storage.Storage) {
		settingsType := reflect.TypeFor[model.Settings]()
		paramsType := reflect.TypeFor[model.UpdateSettingsParams]()

		for i := range settingsType.NumField() {
			field := settingsType.Field(i)
			jsonTag := field.Tag.Get("json")
			if jsonTag == "" {
				t.Errorf("Field %s missing json tag", field.Name)
				continue
			}
			// json tags might have options like "name,omitempty", take only the first part
			jsonKey, _, _ := strings.Cut(jsonTag, ",")

			// 1. Check UpdateSettingsParams
			foundInParams := false
			for pField := range paramsType.Fields() {
				pJsonTag, _, _ := strings.Cut(pField.Tag.Get("json"), ",")
				if pJsonTag == jsonKey {
					foundInParams = true
					// Also check it's a pointer
					if pField.Type.Kind() != reflect.Pointer {
						t.Errorf("Field %s in UpdateSettingsParams should be a pointer", pField.Name)
					}
					break
				}
			}
			if !foundInParams {
				t.Errorf("Key %q (from field %s) missing from UpdateSettingsParams", jsonKey, field.Name)
			}

			// 2. Test round-trip update
			// We'll create a new UpdateSettingsParams and set ONLY this field
			paramsValue := reflect.New(paramsType).Elem()
			for j := range paramsType.NumField() {
				pField := paramsType.Field(j)
				pJsonTag, _, _ := strings.Cut(pField.Tag.Get("json"), ",")
				if pJsonTag == jsonKey {
					// Create a new value of the underlying type
					val := reflect.New(field.Type).Elem()
					switch field.Type.Kind() { //nolint:exhaustive // only the kinds model.Settings uses
					case reflect.String:
						val.SetString("test_" + jsonKey)
					case reflect.Float64:
						val.SetFloat(1.5)
					case reflect.Int, reflect.Int64:
						val.SetInt(42)
					case reflect.Bool:
						val.SetBool(false)
					}
					paramsValue.Field(j).Set(val.Addr())
					break
				}
			}

			params, ok := reflect.TypeAssert[model.UpdateSettingsParams](paramsValue)
			if !ok {
				t.Fatalf("params for %q are %T; want model.UpdateSettingsParams", jsonKey, paramsValue.Interface())
			}
			if ok := s.UpdateSettings(params); !ok {
				t.Errorf("UpdateSettings failed for %q", jsonKey)
			}

			updated := s.GetSettings()
			updatedValue := reflect.ValueOf(updated).Field(i)

			switch field.Type.Kind() { //nolint:exhaustive // only the kinds model.Settings uses
			case reflect.String:
				if updatedValue.String() != "test_"+jsonKey {
					t.Errorf("Round-trip failed for %q: expected %q, got %q (check Settings.Set)", jsonKey, "test_"+jsonKey, updatedValue.String())
				}
			case reflect.Float64:
				if updatedValue.Float() != 1.5 {
					t.Errorf("Round-trip failed for %q: expected 1.5, got %v (check Settings.Set)", jsonKey, updatedValue.Float())
				}
			case reflect.Int, reflect.Int64:
				if updatedValue.Int() != 42 {
					t.Errorf("Round-trip failed for %q: expected 42, got %d (check Settings.Set)", jsonKey, updatedValue.Int())
				}
			case reflect.Bool:
				if updatedValue.Bool() != false {
					t.Errorf("Round-trip failed for %q: expected false, got %v (check Settings.Set)", jsonKey, updatedValue.Bool())
				}
			}
		}
	})
}
