## Programowanie Współbieżne

# Lista 0.

Lista polega na zainstalowaniu i skonfogurowaniu narzędzi potrzebnych na kolejnych listach zadań.

## Linux + Tmux

Jako że w większości pracuję na systemie Windows 11, wybrałem WSL (Ubuntu) i proponowanego na liście tmux'a.

Instalacja WSL: https://learn.microsoft.com/en-us/windows/wsl/install

Instalacja tmux: https://github.com/tmux/tmux/wiki

Przetestowałem polecenie do zapisywania sesji terminala:

```
$ tmux capture-pane -p -S'-' -E'-' -J > my-log
```

## VPN

Szczegółowe informacje o vpn dla studnetów i doktorantów znajdują się tutaj:
https://di.pwr.edu.pl/uslugi/siec/vpn/globalprotect-vpn-dla-studentow

Należy przeprowadzić autoryzację zgodną z poleceniami na liście zerowej.

## SSH i SVN

Wykorzystano parę kluczy używanych do obsługi repozytorium w poprzednim semstrze, przetestowano działanie poleceniem:

```
$ ssh -p 59002 auth@156.17.7.16
```

Repozytorium SVN jest wspólne dla wszytskich kursów, więc tylko sprawdziłem dostęp do niego pod adresem https://repo.cs.pwr.edu.pl/\${NR_INDEKSU}-dir/ oraz przez pakiet subversion z poziomu konsoli:
```
$ svn log https://repo.cs.pwr.edu.pl/${NR_INDEKSU}-dir/${id}/--username ${NR_INDEKSU}
```