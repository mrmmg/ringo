package main

// AppService exposes window/app commands to the frontend (app_quit, window_show_main).
type AppService struct{ desktop *Desktop }

func (s *AppService) Quit()        { s.desktop.Quit() }
func (s *AppService) ShowMain()    { s.desktop.ShowMain() }
func (s *AppService) ClearMissed() { s.desktop.ClearMissed() }
