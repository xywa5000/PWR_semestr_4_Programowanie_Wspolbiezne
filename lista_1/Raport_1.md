## Programowanie współbieżne

# Lista 1.

## Przygotowania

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

Instrukcja przygotowana dla systemu Linux Ubuntu 24.04.2 LTS.

## Zawartość repozytorium

### Pliki otrzymane od prowadzacego

1. travelers.adb - plik w adzie, który jest bazowym konceptem zaprezentowanym na liście zadań
2. random_seeds.ads - plik nagłówkowy biblioteki w Adzie
3. random_seed.adb - plik z definicjami funkcji biblioteki do generowania ziarna
4. display-travel.bash - plik umożliwiający wygodne przeglądanie logów programów z listy
5. Lista 1 (24-25-2).pdf - plik z listą zadań

### Pliki z rozwiązaniami zadań

1. L1_Z1.go
2. L1_Z2.adb
3. L1_Z3.go
4. L1_Z4.adb
5. L1_Z5.go

### Inne pliki

1. Raport_1.md
