package homekit

import (
	"bytes"
	"net/http"
	"time"

	"github.com/brutella/hap/accessory"
	"github.com/brutella/hap/service"
	"github.com/sirupsen/logrus"
)

// LockAccessory representa el abrepuertas electrico como cerradura HomeKit
type LockAccessory struct {
	*accessory.A
	Lock   *service.LockMechanism
	logger *logrus.Logger
}

// NewLockAccessory crea la cerradura y conecta las ordenes de HomeKit con
// la secuencia de apertura real. La apertura se canaliza via HTTP al
// endpoint probado del propio bridge (puerto web 8080).
func NewLockAccessory(logger *logrus.Logger) (*LockAccessory, error) {
	info := accessory.Info{
		Name:         "BTicino Lock",
		Manufacturer: "BTicino",
		Model:        "Class 300X Lock",
		SerialNumber: "LOCK-001",
	}

	acc := accessory.New(info, accessory.TypeDoorLock)

	lockService := service.NewLockMechanism()
	acc.AddS(lockService.S)

	lock := &LockAccessory{
		A:      acc,
		Lock:   lockService,
		logger: logger,
	}

	// Escrituras desde la app Casa / automatizaciones
	lockService.LockTargetState.OnValueRemoteUpdate(lock.handleRemoteTarget)

	lock.SetLocked(true) // Estado inicial: bloqueado
	return lock, nil
}

// handleRemoteTarget procesa el objetivo escrito por el controlador HomeKit
func (l *LockAccessory) handleRemoteTarget(target int) {
	if target == 1 {
		// Bloquear: estado de reposo del abrepuertas
		l.Lock.LockCurrentState.SetValue(1)
		return
	}

	// target == 0: peticion de apertura del portal
	l.logger.Info("Unlock solicitado desde HomeKit - enviando secuencia de apertura")

	// Change this: address of this bridge's web server (example value)
	url := "http://192.168.1.100:8080/api/controls/door/unlock"
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post(url, "application/json", bytes.NewReader([]byte("{}")))
	if err != nil {
		l.logger.WithError(err).Error("Fallo enviando el comando de apertura")
		l.revertToLocked()
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		l.logger.WithField("status", resp.StatusCode).Error("Endpoint de apertura rechazo la peticion")
		l.revertToLocked()
		return
	}

	// Apertura realizada: desbloqueado 5 segundos y vuelve solo
	l.Lock.LockCurrentState.SetValue(0)
	time.AfterFunc(5*time.Second, func() {
		l.Lock.LockCurrentState.SetValue(1)
		l.Lock.LockTargetState.SetValue(1)
	})
}

// revertToLocked devuelve la cerradura a bloqueado tras un fallo
func (l *LockAccessory) revertToLocked() {
	l.Lock.LockCurrentState.SetValue(1)
	l.Lock.LockTargetState.SetValue(1)
}

// SetLocked sets the lock state (lo usan los eventos del bus)
func (l *LockAccessory) SetLocked(locked bool) {
	l.logger.WithField("locked", locked).Info("Door lock state changed")
	if locked {
		l.Lock.LockCurrentState.SetValue(1) // Secured
		l.Lock.LockTargetState.SetValue(1)  // Secured
	} else {
		l.Lock.LockCurrentState.SetValue(0) // Unsecured
		l.Lock.LockTargetState.SetValue(0)  // Unsecured
	}
}

// IsLocked returns the current lock state
func (l *LockAccessory) IsLocked() bool {
	return l.Lock.LockCurrentState.Value() == 1
}
