package camera

import (
	"strconv"
	"strings"
	"time"
)

// ExposureTime is the exposure time of the rpicam driver as a fraction of a second,
// written like on a camera, or ExposureTimeAuto for a fully automatic exposure.
type ExposureTime string

// ExposureTimeAuto lets the camera choose the exposure time and the gain.
const ExposureTimeAuto ExposureTime = "auto"

// Duration returns the exposure time, 0 for ExposureTimeAuto or a value that is no fraction of a second.
func (e ExposureTime) Duration() time.Duration {
	numerator, denominator, found := strings.Cut(string(e), "/")
	if !found {
		return 0
	}

	top, err := strconv.Atoi(numerator)
	if err != nil || top <= 0 {
		return 0
	}
	bottom, err := strconv.Atoi(denominator)
	if err != nil || bottom <= 0 {
		return 0
	}

	return time.Duration(top) * time.Second / time.Duration(bottom)
}

// ExposureMode selects the profile the automatic exposure of the rpicam driver follows.
type ExposureMode string

const (
	// ExposureModeNormal lengthens the exposure time first and raises the gain only once the time is long.
	ExposureModeNormal ExposureMode = "normal"
	// ExposureModeShort keeps the exposure time short and raises the gain earlier,
	// so moving subjects stay sharper at the cost of more noise.
	ExposureModeShort ExposureMode = "short"
)

// WhiteBalance selects the white balance preset of the rpicam driver.
type WhiteBalance string

const (
	WhiteBalanceAuto         WhiteBalance = "auto"
	WhiteBalanceIncandescent WhiteBalance = "incandescent"
	WhiteBalanceTungsten     WhiteBalance = "tungsten"
	WhiteBalanceFluorescent  WhiteBalance = "fluorescent"
	WhiteBalanceIndoor       WhiteBalance = "indoor"
	WhiteBalanceDaylight     WhiteBalance = "daylight"
	WhiteBalanceCloudy       WhiteBalance = "cloudy"
)

// AutofocusMode selects the autofocus mode of a rpicam camera with a focus motor.
type AutofocusMode string

const (
	// AutofocusModeDefault keeps the mode the camera starts with and is the only mode for a lens without a motor.
	AutofocusModeDefault    AutofocusMode = "default"
	AutofocusModeManual     AutofocusMode = "manual"
	AutofocusModeAuto       AutofocusMode = "auto"
	AutofocusModeContinuous AutofocusMode = "continuous"
)

// Denoise selects the noise reduction of the rpicam driver.
type Denoise string

const (
	// DenoiseAuto lets the tools choose, which is a fast reduction for the preview and a thorough one for the still.
	DenoiseAuto    Denoise = "auto"
	DenoiseOff     Denoise = "off"
	DenoiseCDNOff  Denoise = "cdn_off"
	DenoiseCDNFast Denoise = "cdn_fast"
	DenoiseCDNHQ   Denoise = "cdn_hq"
)
