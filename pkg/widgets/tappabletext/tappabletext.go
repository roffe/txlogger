package tappabletext

import (
	"bytes"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/hajimehoshi/go-mp3"
	"github.com/roffe/txlogger/pkg/assets"
	"github.com/roffe/txlogger/pkg/sound"
	"github.com/roffe/txlogger/pkg/widgets/tunnel"
)

var _ fyne.Tappable = (*SecretText)(nil)

type SecretText struct {
	widget.Label
	tappedTimes int
	Taps        int
	Func        func()
}

func New(text string, taps int, fn func()) *SecretText {
	s := &SecretText{
		Label: *widget.NewLabel(text),
		Taps:  taps,
		Func:  fn,
	}
	s.ExtendBaseWidget(s)
	return s
}

func (s *SecretText) Tapped(*fyne.PointEvent) {
	s.tappedTimes++
	//	log.Println("tapped", s.tappedTimes)
	if s.tappedTimes >= s.Taps {
		s.tappedTimes = 0

		fileBytesReader := bytes.NewReader(assets.Korvring)
		decodedMp3, err := mp3.NewDecoder(fileBytesReader)
		if err != nil {
			panic("mp3.NewDecoder failed: " + err.Error())
		}

		player, err := sound.NewPlayer(decodedMp3)
		if err != nil {
			log.Println(err)
		} else {
			player.Play()
		}

		if f := s.Func; f != nil {
			f()
		}

		t := tunnel.New()
		t.SetCredits([]string{
			"SAAB",
			"MattiasC",
			"Dilemma",
			"Just4pLeisure",
			"J.K Nilsson",
			"Manick",
			"Artursson",
			"Schottis",
			"Chriva",
			"Myrtilos",
			"Mackan",
			"Kalej",
			"Bojer",
			"Saab74",
			"JB9",
			"catavares",
			"Richardc9052",
			"rk3",
			"witoldo7",
			"TrionicTuning",
			"o2o Crew",
		})

		d := dialog.NewCustom("You found the secret", "Leif", t, fyne.CurrentApp().Driver().AllWindows()[0])
		d.SetOnClosed(func() {
			if player != nil {
				player.Pause()
			}
			sound.Suspend()
			t.Stop() // the shader animation otherwise repaints until the renderer expires
		})
		d.Show()
	}
}

//func (s *SecretText) Cursor() desktop.Cursor {
//	return desktop.CrosshairCursor
//}
