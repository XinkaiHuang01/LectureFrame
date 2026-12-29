package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo"
)

const videoExtensions = " mp4 mov m4v mkv webm avi flv f4v ts mts m2ts mpg mpeg wmv asf rm rmvb ogv mxf dv ivf "

func videoFiles(ctx context.Context, paths []string) ([]string, []string) {
	var files, issues []string
	seen := make(map[string]bool)
	add := func(path string) {
		if !seen[path] {
			seen[path] = true
			files = append(files, path)
		}
	}
	for _, path := range paths {
		if ctx.Err() != nil {
			break
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			issues = append(issues, "无法读取文件路径")
			continue
		}
		info, err := os.Stat(abs)
		if err != nil {
			issues = append(issues, filepath.Base(abs)+" 无法访问")
			continue
		}
		if !info.IsDir() {
			add(abs)
			continue
		}
		err = filepath.WalkDir(abs, func(p string, d fs.DirEntry, e error) error {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if e != nil {
				issues = append(issues, filepath.Base(p)+" 无法访问")
				return nil
			}
			if d.IsDir() {
				if p != abs && (strings.HasPrefix(d.Name(), ".") || strings.HasSuffix(d.Name(), ".app")) {
					return fs.SkipDir
				}
			} else if d.Type().IsRegular() && !strings.HasPrefix(d.Name(), ".") {
				ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(p)), ".")
				if ext != "" && strings.Contains(videoExtensions, " "+ext+" ") {
					add(p)
				}
			}
			return nil
		})
		if err != nil && ctx.Err() == nil {
			issues = append(issues, err.Error())
		}
	}
	if len(paths) > 0 && len(files) == 0 && len(issues) == 0 {
		issues = append(issues, "所选文件夹中没有找到录像。")
	}
	return files, issues
}

type imports struct {
	videos []video
	issues []string
}

func (s *studio) choose(folder bool) {
	if s.busy != "" || s.modal != nil {
		return
	}
	title := "选择课程录像"
	if folder {
		title = "选择录像文件夹"
	}
	opts := mygo.OpenDialogOptions{Parent: s.win, Title: title, Directory: folder, Multiple: !folder}
	s.importFiles(func() ([]string, error) { return mygo.Dialog.Open(opts) })
}

func (s *studio) drop(paths []string) {
	files := slices.Clone(paths)
	s.importFiles(func() ([]string, error) { return files, nil })
}

func (s *studio) importFiles(read func() ([]string, error)) {
	if s.busy != "" || s.modal != nil {
		return
	}
	ctx := s.startTask("正在导入录像")
	async(s, func() (imports, error) {
		var result imports
		paths, err := read()
		if err != nil {
			return result, err
		}
		files, issues := videoFiles(ctx, paths)
		result.issues = issues
		for i, path := range files {
			if ctx.Err() != nil {
				break
			}
			probe, cancel := context.WithTimeout(ctx, probeTimeout)
			v, err := s.media.probe(probe, path)
			cancel()
			if err != nil {
				result.issues = append(result.issues, filepath.Base(path)+" · "+err.Error())
			} else {
				result.videos = append(result.videos, v)
			}
			s.percent.Store(int32((i + 1) * 100 / len(files)))
		}
		return result, ctx.Err()
	}, func(result imports, err error) {
		s.finishTask()
		if err != nil {
			s.failed(err)
			return
		}
		var first *recording
		for _, v := range result.videos {
			var r *recording
			for _, old := range s.videos {
				if old.Path == v.Path && !old.Trashed {
					r = old
					break
				}
			}
			if r == nil {
				r = newRecording(v, s.defaults)
				s.videos = append(s.videos, r)
			}
			if first == nil {
				first = r
			}
		}
		if first != nil {
			s.open(first)
		}
		if n := len(result.issues); n > 0 {
			msg := strings.Join(result.issues[:min(n, 3)], "\n")
			if n > 3 {
				msg += fmt.Sprintf("\n另有 %d 个文件未导入。", n-3)
			}
			s.failed(errors.New(msg))
		} else if n := len(result.videos); n > 1 {
			s.say(fmt.Sprintf("本次导入 %d 段录像，可在录像列表中切换。", n))
		}
	})
}

func (s *studio) remove(r *recording) {
	if s.busy != "" {
		return
	}
	discard := func() {
		s.videos = slices.DeleteFunc(s.videos, func(item *recording) bool { return item == r })
		if r == s.active {
			s.active = nil
		}
	}
	if len(r.Pages) > 0 && r.Dirty {
		s.confirm("移除这段录像？", "未导出的选页和裁切会丢失。原录像和已保存的 PDF 都会保留。", "移除", discard)
	} else {
		discard()
	}
}
