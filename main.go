package main

import (
	"fmt"
	"github.com/pkg/profile"
	"math/rand"
	"medvil/app"
	"os"
	"runtime"
	"runtime/debug"
	"strconv"
	"time"
)

func main() {
	defer func() {
		if r := recover(); r != nil {
			crashMsg := fmt.Sprintf("%v", r)
			crashLog := string(debug.Stack())
			fmt.Println(crashMsg)
			fmt.Println(crashLog)
			f, _ := os.Create("crash.log")
			f.Write([]byte(crashMsg))
			f.Write([]byte(crashLog))
			f.Close()
		}
	}()

	if os.Getenv("MEDVIL_PROFILE") == "1" {
		// This crashes the Mac app bundle for some reason
		defer profile.Start(profile.ProfilePath(".")).Stop()
	}

	rand.Seed(time.Now().UnixNano())
	game, err := app.New("Medville")
	if err != nil {
		panic(err)
	}

	fmt.Println("Init done")
	fmt.Println("CPUs: " + strconv.Itoa(runtime.NumCPU()))

	game.Run()
}
