package homekit

import (
	"time"

	"github.com/brutella/hap/accessory"
	"github.com/brutella/hap/service"
	"github.com/sirupsen/logrus"
)

// DoorbellAccessory: timbre HomeKit real + sensor de movimiento
type DoorbellAccessory struct {
	*accessory.A
	Doorbell    *service.Doorbell
	Motion      *service.MotionSensor
	logger      *logrus.Logger
	motionTimer *time.Timer
}

// NewDoorbellAccessory crea timbre real (Doorbell + MotionSensor)
func NewDoorbellAccessory(logger *logrus.Logger) (*DoorbellAccessory, error) {
	info := accessory.Info{
		Name:         "BTicino Doorbell",
		Manufacturer: "BTicino",
		Model:        "Class 300X Doorbell",
		SerialNumber: "DOORBELL-001",
	}

	acc := accessory.New(info, accessory.TypeVideoDoorbell)

	// Servicio Doorbell: dispara la notificacion de timbre en iOS/watchOS
	doorbellService := service.NewDoorbell()
	acc.AddS(doorbellService.S)

	// Sensor de movimiento: para automatizaciones y Apple TV
	motionService := service.NewMotionSensor()
	acc.AddS(motionService.S)

	return &DoorbellAccessory{
		A:        acc,
		Doorbell: doorbellService,
		Motion:   motionService,
		logger:   logger,
	}, nil
}

// Ring dispara evento de timbre (pulsacion simple) y activa motion 10s
func (d *DoorbellAccessory) Ring() {
	d.logger.Info("Doorbell ring detected - updating HomeKit")

	// 0 = pulsacion simple -> notificacion de timbre
	// La notificacion de timbre la emite la camara Portal (Homebridge/Pi),
	// que anade imagen y popup en ATV. Aqui solo actualizamos motion para
	// automatizaciones; NO disparamos ProgrammableSwitchEvent (evita doble aviso).
	_ = d.Doorbell

	// Motion ON, auto-OFF a los 10 segundos
	d.Motion.MotionDetected.SetValue(true)
	if d.motionTimer != nil {
		d.motionTimer.Stop()
	}
	d.motionTimer = time.AfterFunc(10*time.Second, func() {
		d.Motion.MotionDetected.SetValue(false)
	})
}
