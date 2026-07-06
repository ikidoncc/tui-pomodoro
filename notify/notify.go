package notify

import (
	"fmt"
	"os/exec"

	"github.com/gen2brain/beeep"
)

// SendNotification envia uma notificação de sistema para a área de trabalho
func SendNotification(title, message string, sound bool) {
	// Tenta usar o beeep
	err := beeep.Notify(title, message, "")
	if err != nil {
		// Fallback para notify-send no Linux se beeep falhar
		_ = exec.Command("notify-send", title, message).Run()
	}

	if sound {
		PlaySound()
	}
}

// PlaySound toca um bip de alerta no terminal ou via comando de som do sistema
func PlaySound() {
	// Beep de terminal
	fmt.Print("\a")

	// Tentativas de tocar som nativo no Linux (canberra-gtk-play ou paplay)
	_ = exec.Command("canberra-gtk-play", "--id=message-new-instant").Run()
}
