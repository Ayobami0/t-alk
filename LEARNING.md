[2 Dec 2026]
Today i learnt
- That it is possible to specify a fd (file descriptor) to ffmpeg to redirect the output 
- The [ExtraFiles](https://pkg.go.dev/os/exec#Cmd.ExtraFiles) field in the exec.Cmd struct allows you to specify multiple files that can be included in the inherited file process
- You can use a send to a channel as a case in a select
[5 Dec 2026]
Today i learnt
- Using string(n), where n is an int, will convert the int to a string of the corresponding unicode character. To convert an int to a string representation of the number, use strconv.Itoa(n)
- Half block rendering works in the terminal by using the unicode character "▀" to represent a cell. This then the top half of the cell is filled with the foreground color and the bottom half is filled with the background color. This means that you can use two pixels to represent a single cell in the terminal, effectively doubling the resolution of your rendering.
- What a busy-wait is and how it works. A busy-wait is a loop that continuously checks for a condition to be met, without yielding control to other processes. This can lead to high CPU usage and is generally not recommended for long-running tasks.
