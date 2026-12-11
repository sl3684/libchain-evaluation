# Validity of B-REP3-20261116

Foreign CPU: mean CPU of processes outside the system under test, the gateway, Docker, the measurement tools and the kernel, in % of one core. A cell is valid at 25% or less; a repetition is valid only if every cell is valid.

## B-REP3-20261116-r1: valid

| cell | seconds | foreign CPU | top foreign processes | valid |
|---|---|---|---|---|
| C0-read-10 | 59 | 1.4 | mysqld 0.7, bash 0.3, node 0.1 | yes |
| C0-read-100 | 59 | 1 | mysqld 0.5, bash 0.3, systemd 0.1 | yes |
| C0-read-500 | 59 | 5.9 | gnome-shell 3.6, gnome-text-edit 0.7, gnome-terminal- 0.6 | yes |
| C0-write-10 | 59 | 1.7 | mysqld 0.8, bash 0.3, node 0.3 | yes |
| C0-write-100 | 59 | 1.1 | mysqld 0.5, bash 0.3, gvfs-udisks2-vo 0.1 | yes |
| C0-write-500 | 59 | 0.8 | mysqld 0.4, bash 0.3, systemd 0.1 | yes |
| C1-read-10 | 53 | 1.9 | mysqld 0.7, bash 0.7, node 0.2 | yes |
| C1-read-100 | 52 | 1.5 | bash 0.7, mysqld 0.5, node 0.1 | yes |
| C1-read-500 | 49 | 1.4 | bash 0.8, mysqld 0.3, node 0.1 | yes |
| C1-write-10 | 55 | 1.8 | mysqld 0.7, bash 0.7, node 0.2 | yes |
| C1-write-100 | 51 | 1.6 | bash 0.8, mysqld 0.4, node 0.1 | yes |
| C1-write-500 | 65 | 1.5 | bash 0.8, mysqld 0.4, node 0.1 | yes |
| C2-read-10 | 53 | 2.1 | mysqld 0.8, bash 0.7, node 0.2 | yes |
| C2-read-100 | 52 | 1.6 | bash 0.7, mysqld 0.5, node 0.1 | yes |
| C2-read-500 | 49 | 1.5 | bash 0.8, mysqld 0.3, gvfs-udisks2-vo 0.1 | yes |
| C2-write-10 | 53 | 2 | mysqld 0.7, bash 0.7, node 0.2 | yes |
| C2-write-100 | 51 | 1.7 | bash 0.7, mysqld 0.4, node 0.1 | yes |
| C2-write-500 | 70 | 1.6 | bash 0.8, mysqld 0.5, node 0.1 | yes |

## B-REP3-20261116-r2: valid

| cell | seconds | foreign CPU | top foreign processes | valid |
|---|---|---|---|---|
| C0-read-10 | 59 | 1.5 | mysqld 0.8, bash 0.3, gvfs-udisks2-vo 0.1 | yes |
| C0-read-100 | 59 | 1.1 | mysqld 0.5, bash 0.2, gvfs-udisks2-vo 0.1 | yes |
| C0-read-500 | 59 | 0.9 | mysqld 0.4, bash 0.3, systemd 0.1 | yes |
| C0-write-10 | 59 | 1.6 | mysqld 0.7, bash 0.3, node 0.3 | yes |
| C0-write-100 | 59 | 1 | mysqld 0.5, bash 0.2, gvfs-udisks2-vo 0.1 | yes |
| C0-write-500 | 59 | 0.9 | mysqld 0.4, bash 0.3, gvfs-udisks2-vo 0.1 | yes |
| C1-read-10 | 53 | 2.1 | mysqld 0.8, bash 0.7, node 0.2 | yes |
| C1-read-100 | 52 | 1.5 | bash 0.7, mysqld 0.5, node 0.1 | yes |
| C1-read-500 | 49 | 1.5 | bash 0.8, mysqld 0.3, node 0.1 | yes |
| C1-write-10 | 55 | 1.8 | mysqld 0.7, bash 0.7, node 0.2 | yes |
| C1-write-100 | 51 | 1.6 | bash 0.8, mysqld 0.4, node 0.1 | yes |
| C1-write-500 | 72 | 1.6 | bash 0.8, mysqld 0.5, node 0.1 | yes |
| C2-read-10 | 53 | 2 | mysqld 0.7, bash 0.7, node 0.2 | yes |
| C2-read-100 | 52 | 1.6 | bash 0.7, mysqld 0.5, node 0.1 | yes |
| C2-read-500 | 49 | 1.5 | bash 0.8, mysqld 0.3, node 0.1 | yes |
| C2-write-10 | 53 | 2 | bash 0.7, mysqld 0.7, node 0.2 | yes |
| C2-write-100 | 50 | 1.5 | bash 0.7, mysqld 0.4, node 0.1 | yes |
| C2-write-500 | 66 | 1.6 | bash 0.8, mysqld 0.5, node 0.1 | yes |

## B-REP3-20261116-r3: valid

| cell | seconds | foreign CPU | top foreign processes | valid |
|---|---|---|---|---|
| C0-read-10 | 59 | 1.4 | mysqld 0.8, bash 0.3, gvfs-udisks2-vo 0.1 | yes |
| C0-read-100 | 59 | 1.1 | mysqld 0.5, bash 0.3, gvfs-udisks2-vo 0.1 | yes |
| C0-read-500 | 59 | 0.8 | mysqld 0.4, bash 0.3, systemd 0.1 | yes |
| C0-write-10 | 59 | 1.6 | mysqld 0.7, node 0.3, bash 0.3 | yes |
| C0-write-100 | 59 | 1.1 | mysqld 0.5, bash 0.3, gvfs-udisks2-vo 0.1 | yes |
| C0-write-500 | 59 | 0.8 | mysqld 0.4, bash 0.3, gjs 0.0 | yes |
| C1-read-10 | 53 | 2 | mysqld 0.8, bash 0.7, node 0.2 | yes |
| C1-read-100 | 52 | 1.5 | bash 0.7, mysqld 0.5, node 0.1 | yes |
| C1-read-500 | 49 | 1.5 | bash 0.8, mysqld 0.3, node 0.1 | yes |
| C1-write-10 | 54 | 1.7 | bash 0.7, mysqld 0.6, node 0.2 | yes |
| C1-write-100 | 51 | 1.6 | bash 0.7, mysqld 0.5, node 0.1 | yes |
| C1-write-500 | 72 | 1.8 | bash 0.8, mysqld 0.5, node 0.2 | yes |
| C2-read-10 | 53 | 1.9 | mysqld 0.8, bash 0.7, node 0.2 | yes |
| C2-read-100 | 52 | 1.5 | bash 0.7, mysqld 0.5, node 0.1 | yes |
| C2-read-500 | 49 | 1.5 | bash 0.8, mysqld 0.3, gvfs-udisks2-vo 0.1 | yes |
| C2-write-10 | 55 | 1.8 | bash 0.7, mysqld 0.6, node 0.2 | yes |
| C2-write-100 | 51 | 1.7 | bash 0.8, mysqld 0.5, node 0.1 | yes |
| C2-write-500 | 68 | 1.6 | bash 0.8, mysqld 0.5, node 0.1 | yes |

## B-REP3-20261116-r4: valid

| cell | seconds | foreign CPU | top foreign processes | valid |
|---|---|---|---|---|
| C0-read-10 | 59 | 1.4 | mysqld 0.8, bash 0.3, systemd 0.1 | yes |
| C0-read-100 | 60 | 1.1 | mysqld 0.5, bash 0.3, gvfs-udisks2-vo 0.1 | yes |
| C0-read-500 | 59 | 0.9 | mysqld 0.4, bash 0.2, gvfs-udisks2-vo 0.1 | yes |
| C0-write-10 | 59 | 1.9 | mysqld 0.8, node 0.3, bash 0.3 | yes |
| C0-write-100 | 59 | 1 | mysqld 0.5, bash 0.3, gvfs-udisks2-vo 0.1 | yes |
| C0-write-500 | 59 | 0.9 | mysqld 0.4, bash 0.3, gvfs-udisks2-vo 0.1 | yes |
| C1-read-10 | 53 | 1.8 | mysqld 0.7, bash 0.7, node 0.2 | yes |
| C1-read-100 | 51 | 22.8 | snapd 11.3, xdelta3 7.6, systemd 1.4 | yes |
| C1-read-500 | 49 | 2 | bash 0.8, systemd-journal 0.4, mysqld 0.3 | yes |
| C1-write-10 | 55 | 1.7 | bash 0.7, mysqld 0.6, node 0.2 | yes |
| C1-write-100 | 49 | 1.7 | bash 0.8, mysqld 0.4, node 0.1 | yes |
| C1-write-500 | 65 | 1.6 | bash 0.8, mysqld 0.4, node 0.1 | yes |
| C2-read-10 | 53 | 1.6 | bash 0.6, mysqld 0.5, node 0.2 | yes |
| C2-read-100 | 52 | 1.7 | bash 0.7, mysqld 0.5, gvfs-udisks2-vo 0.1 | yes |
| C2-read-500 | 49 | 1.6 | bash 0.8, mysqld 0.3, node 0.1 | yes |
| C2-write-10 | 54 | 1.7 | bash 0.7, mysqld 0.6, node 0.1 | yes |
| C2-write-100 | 51 | 1.7 | bash 0.7, mysqld 0.5, node 0.1 | yes |
| C2-write-500 | 71 | 1.5 | bash 0.8, mysqld 0.4, node 0.1 | yes |

## B-REP3-20261116-r5: valid

| cell | seconds | foreign CPU | top foreign processes | valid |
|---|---|---|---|---|
| C0-read-10 | 59 | 1.1 | mysqld 0.5, bash 0.3, gvfs-udisks2-vo 0.1 | yes |
| C0-read-100 | 59 | 1 | mysqld 0.4, bash 0.2, gvfs-udisks2-vo 0.1 | yes |
| C0-read-500 | 59 | 0.8 | mysqld 0.4, bash 0.2, gvfs-udisks2-vo 0.1 | yes |
| C0-write-10 | 59 | 1.3 | mysqld 0.5, node 0.3, bash 0.2 | yes |
| C0-write-100 | 59 | 0.9 | mysqld 0.5, bash 0.2, systemd 0.1 | yes |
| C0-write-500 | 59 | 1 | mysqld 0.4, bash 0.3, systemd 0.1 | yes |
| C1-read-10 | 53 | 2 | mysqld 0.7, bash 0.7, node 0.2 | yes |
| C1-read-100 | 52 | 1.5 | bash 0.7, mysqld 0.5, node 0.1 | yes |
| C1-read-500 | 49 | 1.6 | bash 0.8, mysqld 0.3, node 0.1 | yes |
| C1-write-10 | 53 | 1.8 | mysqld 0.7, bash 0.7, node 0.2 | yes |
| C1-write-100 | 49 | 1.6 | bash 0.8, mysqld 0.4, gvfs-udisks2-vo 0.1 | yes |
| C1-write-500 | 72 | 1.7 | bash 0.8, mysqld 0.5, node 0.1 | yes |
| C2-read-10 | 53 | 1.8 | bash 0.7, mysqld 0.6, node 0.2 | yes |
| C2-read-100 | 52 | 1.5 | bash 0.7, mysqld 0.5, node 0.1 | yes |
| C2-read-500 | 48 | 1.6 | bash 0.8, mysqld 0.3, node 0.1 | yes |
| C2-write-10 | 54 | 1.5 | bash 0.7, mysqld 0.5, node 0.1 | yes |
| C2-write-100 | 51 | 1.6 | bash 0.7, mysqld 0.4, node 0.1 | yes |
| C2-write-500 | 72 | 1.6 | bash 0.8, mysqld 0.4, node 0.1 | yes |

Valid repetitions: B-REP3-20261116-r1, B-REP3-20261116-r2, B-REP3-20261116-r3, B-REP3-20261116-r4, B-REP3-20261116-r5
