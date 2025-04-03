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
### Pliki otrzymane od prowadzacego

1. travelers.adb - plik w adzie, który jest bazowym konceptem zaprezentowanym na liście zadań
2. display-travel.bash - plik umozliwiający wygodne przeglądanie logów programów z listy
