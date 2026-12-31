//go:build ios && !server && wails_no_location

package application

/*
#cgo CFLAGS: -x objective-c -fmodules -fobjc-arc -DWAILS_NO_LOCATION
#include "mobile_features_ios.h"
*/
import "C"

// GetLocation emits an error on common:location when location is not built in.
func (iosManager) GetLocation() { C.ios_location_unavailable() }
