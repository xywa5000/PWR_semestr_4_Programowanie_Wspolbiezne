# Programowanie współbiezne

## Lista 1.

### Przygotowania

Instalacja kompilatora języka Ada:

```
$ sudo apt update && sudo apt upgrade -y
$ sudo apt install gnat -y
$ gnat --version
```

Użycie kompilatora:

```
$ gnatmake hello.adb
$ ./hello
```

Instalacja kompilatora języka Go:

```
$ sudo apt update && sudo apt upgrade -y
$ sudo apt install golang -y
$ go version
```

Użycie kompilatora:

```
# kompilacja do pliku binarnego
$ go build hello.go
$ ./hello

# uruchomienie bez kompilacji do pliku
$ go run hello.go
```
