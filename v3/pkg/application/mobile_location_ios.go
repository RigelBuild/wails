//go:build ios && !server && !wails_no_location

package application

/*
#cgo LDFLAGS: -framework CoreLocation
#include "mobile_features_ios.h"
*/
import "C"

// GetLocation requests a one-shot location fix and emits the common:location event.
func (iosManager) GetLocation() { C.ios_get_location() }
