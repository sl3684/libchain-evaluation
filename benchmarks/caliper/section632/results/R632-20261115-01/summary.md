# Section 6.3.2 benchmark: run R632-20261115-01

Full platform chaincode `ev-lifecycle`, Hyperledger Caliper 0.6.0. Latency in seconds. The Caliper throughput counts every completed transaction, failed ones included; successful TPS counts only successful transactions, over the whole round. Fabric CPU is the sum over the four peers, the orderer and the chaincode containers, where 100% is one core; Fabric memory is the peak of the same sum; host CPU is the share of all four cores in use.

| Data source | Operation | Target TPS | Send rate | Success | Fail | Success rate | Avg latency | Max latency | Throughput (TPS) | Successful TPS | Fabric CPU | Fabric memory (MB) | Host CPU |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| Human operator | upload | 1 | 1 | 62 | 0 | 100% | 1.35 | 2.04 | 1 | 0.9 | 8.2% | 564 | 4.6% |
| Human operator | upload | 25 | 25 | 1502 | 0 | 100% | 0.2 | 2.03 | 24.2 | 22.1 | 26.8% | 548 | 12.5% |
| Human operator | upload | 50 | 50 | 3002 | 0 | 100% | 0.11 | 2.03 | 48.4 | 44 | 49.2% | 564 | 19.3% |
| Human operator | upload | 100 | 100 | 6002 | 0 | 100% | 0.07 | 2.04 | 96.8 | 88.1 | 96.9% | 611 | 34.3% |
| Human operator | upload | 200 | 200 | 12002 | 0 | 100% | 0.08 | 2.03 | 193.5 | 176.3 | 186.1% | 639 | 67.8% |
| Human operator | upload | 500 | 225.7 | 13544 | 0 | 100% | 13.5 | 25.21 | 210.2 | 192.2 | 296.9% | 1018 | 81.5% |
| Assessment service | upload | 1 | 1 | 62 | 0 | 100% | 1.16 | 2.05 | 1 | 0.9 | 9% | 740 | 4.4% |
| Assessment service | upload | 25 | 25 | 1502 | 0 | 100% | 0.2 | 2.03 | 24.2 | 22.1 | 27.5% | 717 | 12.4% |
| Assessment service | upload | 50 | 50 | 3002 | 0 | 100% | 0.11 | 2.03 | 48.4 | 44.1 | 47.7% | 778 | 19.3% |
| Assessment service | upload | 100 | 100 | 6002 | 0 | 100% | 0.07 | 2.03 | 96.7 | 88.2 | 97.3% | 900 | 36.2% |
| Assessment service | upload | 200 | 199.1 | 9484 | 2483 | 79.3% | 7.48 | 27.23 | 179.8 | 130.5 | 302.2% | 1229 | 79.9% |
| Assessment service | upload | 500 | 287.7 | 3440 | 13827 | 19.9% | 48.73 | 77.06 | 184.9 | 34.6 | 410.4% | 1780 | 83.6% |
| IoT device | upload | 1 | 1 | 62 | 0 | 100% | 1.26 | 2.08 | 1 | 0.9 | 10.1% | 959 | 4.8% |
| IoT device | upload | 25 | 25 | 1502 | 0 | 100% | 0.2 | 2.04 | 24.2 | 22 | 31.2% | 979 | 13.4% |
| IoT device | upload | 50 | 50 | 3002 | 0 | 100% | 0.11 | 2.02 | 48.4 | 44.1 | 56.2% | 937 | 21.7% |
| IoT device | upload | 100 | 100 | 6002 | 0 | 100% | 0.07 | 2.04 | 96.7 | 88.2 | 115.2% | 980 | 40.9% |
| IoT device | upload | 200 | 200 | 11583 | 419 | 96.5% | 3.8 | 9.58 | 193.4 | 170.1 | 245% | 1203 | 80.6% |
| IoT device | upload | 500 | 500 | 3084 | 26918 | 10.3% | 28.67 | 58.4 | 483 | 45.2 | 243.6% | 1430 | 86.6% |
| Human operator | query | 1 | 1 | 62 | 0 | 100% | 0.01 | 0.01 | 1 | 0.9 | 8.4% | 1041 | 4.4% |
| Human operator | query | 25 | 25 | 1502 | 0 | 100% | 0.01 | 0.02 | 25 | 22.7 | 12.4% | 1009 | 7.3% |
| Human operator | query | 50 | 50 | 3002 | 0 | 100% | 0 | 0.02 | 50 | 45.4 | 15.9% | 844 | 12.6% |
| Human operator | query | 100 | 100 | 6002 | 0 | 100% | 0 | 0.02 | 100 | 90.8 | 29.2% | 844 | 25.8% |
| Human operator | query | 200 | 200 | 12002 | 0 | 100% | 0 | 0.02 | 200 | 181.5 | 41.1% | 808 | 22.6% |
| Human operator | query | 500 | 500 | 30002 | 0 | 100% | 0 | 0.02 | 500 | 453.8 | 89.4% | 808 | 43.5% |
| Assessment service | query | 1 | 1 | 62 | 0 | 100% | 0.01 | 0.01 | 1 | 0.9 | 5.4% | 808 | 7.3% |
| Assessment service | query | 25 | 25 | 1502 | 0 | 100% | 0 | 0.01 | 25 | 22.7 | 10.1% | 809 | 14.2% |
| Assessment service | query | 50 | 50 | 3002 | 0 | 100% | 0 | 0.02 | 50 | 45.4 | 15.2% | 808 | 14.8% |
| Assessment service | query | 100 | 100 | 6002 | 0 | 100% | 0 | 0.02 | 100 | 90.8 | 26.3% | 808 | 23.3% |
| Assessment service | query | 200 | 200 | 12002 | 0 | 100% | 0 | 0.03 | 200 | 181.5 | 47% | 807 | 34.8% |
| Assessment service | query | 500 | 500 | 30000 | 0 | 100% | 0.01 | 0.04 | 500 | 453.8 | 102.6% | 809 | 60.9% |
| IoT device | query | 1 | 1 | 62 | 0 | 100% | 0.01 | 0.01 | 1 | 0.9 | 4.6% | 793 | 11.5% |
| IoT device | query | 25 | 25 | 1502 | 0 | 100% | 0 | 0.01 | 25 | 22.7 | 10% | 794 | 13.9% |
| IoT device | query | 50 | 50 | 3002 | 0 | 100% | 0 | 0.01 | 50 | 45.4 | 14.4% | 794 | 9.4% |
| IoT device | query | 100 | 100 | 6002 | 0 | 100% | 0 | 0.01 | 100 | 90.8 | 20.8% | 793 | 11.3% |
| IoT device | query | 200 | 200 | 12002 | 0 | 100% | 0 | 0.01 | 200 | 181.5 | 35.8% | 794 | 18.4% |
| IoT device | query | 500 | 500 | 30002 | 0 | 100% | 0 | 0.02 | 500 | 453.8 | 83.1% | 794 | 40.7% |
