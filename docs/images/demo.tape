# The recording of the dashboard for the README. docs/images/record.sh runs it with the
# traffic of a walk through the labyrinths; the window is cut to the frame of the dashboard.
Output demo.gif

Set Shell bash
Set FontSize 14
Set Width 900
Set Height 540
Set Framerate 10
Set TypingSpeed 30ms

Type "./succubus serve --scenarios scenarios --listen 127.0.0.1:8080 --management 127.0.0.1:9091 --seed 7"
Enter
Sleep 31s
