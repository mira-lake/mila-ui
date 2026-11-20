//go:build !js

package main

import (
	"github.com/egoist/mygo"

	"github.com/mira-lake/mila-ui/internal/gallery"
	"github.com/mira-lake/mila-ui/ui/dropzone"
)

func configureFilePicker(s *gallery.State, window *mygo.Window) {
	s.ConfigureFilePicker(func(req dropzone.PickerRequest, deliver func(gallery.HostFileSelection)) {
		var filters []mygo.FileFilter
		if len(req.Filter.Extensions) > 0 || len(req.Filter.MIMETypes) > 0 {
			filters = []mygo.FileFilter{{
				Name:       req.Title,
				Extensions: req.Filter.Extensions,
				MIMETypes:  req.Filter.MIMETypes,
			}}
		}
		opts := mygo.OpenDialogOptions{
			Parent:   window,
			Title:    req.Title,
			Filters:  filters,
			Multiple: req.Multiple,
		}
		go func() {
			paths, err := mygo.Dialog.Open(opts)
			if err != nil {
				deliver(gallery.HostFileSelection{})
				return
			}
			deliver(gallery.HostFileSelection{Paths: paths})
		}()
	})
}
