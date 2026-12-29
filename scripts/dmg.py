"""Finder presents the app and Applications folder on a printed frame cue."""
files = [defines["app"]]
symlinks = {"Applications": "/Applications"}
icon_locations = {"LectureFrame.app": (144, 128), "Applications": (456, 128)}
window_rect = ((160, 140), (600, 288))
background = "build/drag.png"
icon = "resources/macos/AppIcon.icns"
icon_size = 112
text_size = 13
format = "UDZO"
show_status_bar = show_toolbar = show_pathbar = show_sidebar = False
