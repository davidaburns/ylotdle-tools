package main

import (
	"io"
	"log"
	"sync"

	"github.com/AllenDang/cimgui-go/backend"
	"github.com/AllenDang/cimgui-go/backend/glfwbackend"
	"github.com/AllenDang/cimgui-go/imgui"
	"github.com/AllenDang/cimgui-go/imguizmo"
	"github.com/davidaburns/ylotdle-tools/build"
)

const TOC_FILENAME string = "YGO_2020.toc"
const DAT_FILENAME string = "YGO_2020.dat"

type ConsoleCapture struct {
	mu sync.RWMutex
	lines []string
	writer io.Writer
	reader *io.PipeReader
	maxLines int
}


var showDemoWindow bool

func afterCreateContext() {}

func beforeDestroyContext() {}

func loop() {
	imgui.ClearSizeCallbackPool()
	imguizmo.BeginFrame()
	imgui.ShowDemoWindowV(&showDemoWindow)
}

func main() {
	build := build.NewBuildInfo()
	log.Print(build.String())

	be, err := backend.CreateBackend(glfwbackend.NewGLFWBackend())
	if err != nil {
		log.Fatalf("Failed to create editor backend: %v", err)
	}

	be.SetAfterCreateContextHook(afterCreateContext)
	be.SetBeforeDestroyContextHook(beforeDestroyContext)
	be.SetBgColor(imgui.NewVec4(0.45, 0.55, 0.6, 1.0))
	be.CreateWindow("Hello World", 1200, 900)
	be.Run(loop)

}
