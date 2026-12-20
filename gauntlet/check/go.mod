// The recorded emission is a module of its own so that who installs the language does not download it: `go install ADDRESS` fetches a module's every file but those below another go.mod, and these are 54 MB of its 79 (ADR 0259). Nothing is built here.
module github.com/hamzamez/Oroboros/gauntlet/check

go 1.26
