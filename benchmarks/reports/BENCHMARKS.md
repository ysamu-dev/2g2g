## 📈 Évolution des performances (v1.0.0 → v1.1.0 → v1.2.0 → v1.3.0 → v1.4.0 → v2.0.0-dev)

| Benchmark | Temps (`v1.0.0`) | Temps (`v1.1.0`) | Temps (`v1.2.0`) | Temps (`v1.3.0`) | Temps (`v1.4.0`) | Temps (`v2.0.0-dev`) | Gain Temps (→`v2.0.0-dev`) | Gain Débit (→`v2.0.0-dev`) | Gain RAM (→`v2.0.0-dev`) | Disque (`v2.0.0-dev`) | Profil CPU (`v2.0.0-dev`) |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| **`Release_Matrix/ManySmallFiles/1k/1_MergeOnly_DefaultRAM`** | 60.16 ms | 61.79 ms | 66.65 ms | 65.28 ms | 66.54 ms | 63.76 ms | 🔴 +6.0% | 🔴 -5.7% | 🔴 +22.5% | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/ManySmallFiles/1k/2_Sort_DefaultRAM`** | 61.30 ms | 62.15 ms | 66.27 ms | 68.79 ms | 66.75 ms | 63.72 ms | 🔴 +4.0% | 🔴 -4.0% | 🔴 +23.0% | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/ManySmallFiles/1k/3_Stream_DefaultRAM`** | — | 65.62 ms | 64.67 ms | 64.88 ms | 67.44 ms | 59.69 ms | 🟢 **-9.0%** | 🟢 **+9.7%** | 🔴 +7.3% | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/ManySmallFiles/10k/1_MergeOnly_DefaultRAM`** | 184.18 ms | 191.89 ms | 207.53 ms | 188.95 ms | 190.12 ms | 178.17 ms | 🟢 **-3.3%** | 🟢 **+3.5%** | 🟢 **-23.6%** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/ManySmallFiles/10k/2_Sort_DefaultRAM`** | 218.81 ms | 218.33 ms | 195.32 ms | 199.26 ms | 196.05 ms | 170.70 ms | 🟢 **-22.0%** | 🟢 **+28.1%** | 🔴 +21.0% | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/ManySmallFiles/10k/3_Stream_DefaultRAM`** | — | 193.07 ms | 193.91 ms | 198.06 ms | 198.83 ms | 120.15 ms | 🟢 **-37.8%** | 🟢 **+60.6%** | 🟢 **-20.2%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/ManySmallFiles/100k/1_MergeOnly_DefaultRAM`** | 595.98 ms | 621.02 ms | 597.77 ms | 587.36 ms | 587.16 ms | 415.23 ms | 🟢 **-30.3%** | 🟢 **+43.5%** | 🟢 **-85.9%** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/ManySmallFiles/100k/2_Sort_DefaultRAM`** | 1.07 s | 764.20 ms | 708.21 ms | 711.24 ms | 732.00 ms | 436.36 ms | 🟢 **-59.1%** | 🟢 **+144.7%** | 🟢 **-28.2%** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/ManySmallFiles/100k/3_Stream_DefaultRAM`** | — | 647.31 ms | 636.07 ms | 635.07 ms | 651.30 ms | 319.41 ms | 🟢 **-50.7%** | 🟢 **+102.5%** | 🟢 **-82.0%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/1k/1_MergeOnly_DefaultRAM`** | 48.35 ms | 51.89 ms | 49.40 ms | 51.41 ms | 53.26 ms | 57.98 ms | 🔴 +19.9% | 🔴 -17.0% | 🔴 +12.0% | 0 Mo | 💾 Limité Disque (I/O) |
| **`Release_Matrix/FewLargeFiles/1k/2_Sort_DefaultRAM`** | 54.20 ms | 51.23 ms | 49.28 ms | 50.56 ms | 50.67 ms | 49.94 ms | 🟢 **-7.9%** | 🟢 **+7.5%** | 🔴 +11.3% | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/1k/3_Stream_DefaultRAM`** | — | 54.85 ms | 49.30 ms | 53.94 ms | 52.87 ms | 51.63 ms | 🟢 **-5.9%** | 🟢 **+6.3%** | 🔴 +10.4% | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/10k/1_MergeOnly_DefaultRAM`** | 99.16 ms | 78.46 ms | 80.24 ms | 80.73 ms | 88.02 ms | 65.10 ms | 🟢 **-34.3%** | 🟢 **+52.1%** | 🟢 **-29.0%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/10k/2_Sort_DefaultRAM`** | 189.63 ms | 124.22 ms | 122.01 ms | 90.05 ms | 129.22 ms | 95.11 ms | 🟢 **-49.8%** | 🟢 **+99.3%** | 🟢 **-19.2%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/10k/3_Stream_DefaultRAM`** | — | 154.59 ms | 114.90 ms | 83.10 ms | 119.72 ms | 86.31 ms | 🟢 **-44.2%** | 🟢 **+78.4%** | 🟢 **-24.3%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/100k/1_MergeOnly_DefaultRAM`** | 383.08 ms | 407.25 ms | 359.68 ms | 349.47 ms | 370.79 ms | 197.04 ms | 🟢 **-48.6%** | 🟢 **+94.2%** | 🟢 **-86.9%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/100k/2_Sort_DefaultRAM`** | 1.01 s | 698.50 ms | 628.66 ms | 475.93 ms | 717.28 ms | 275.39 ms | 🟢 **-72.8%** | 🟢 **+268.5%** | 🟢 **-46.7%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/100k/3_Stream_DefaultRAM`** | — | 400.42 ms | 390.14 ms | 386.72 ms | 390.49 ms | 227.12 ms | 🟢 **-43.3%** | 🟢 **+76.0%** | 🟢 **-83.7%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/ManySmallFiles/1M/1_MergeOnly_LowRAM_64MB`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 2.02 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/ManySmallFiles/1M/1_MergeOnly_DefaultRAM`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 1.99 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/ManySmallFiles/1M/1_MergeOnly_MidRAM_2GB`** | 3.74 s | 3.87 s | 3.74 s | 3.80 s | 3.92 s | 2.02 s | 🟢 **-46.1%** | 🟢 **+85.4%** | 🟢 **-98.2%** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/ManySmallFiles/1M/1_MergeOnly_FullRAM_10GB`** | 3.77 s | 3.84 s | 3.78 s | 3.88 s | 4.08 s | 1.99 s | 🟢 **-47.2%** | 🟢 **+89.5%** | 🟢 **-98.3%** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/ManySmallFiles/1M/2_Sort_LowRAM_64MB`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 6.81 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/ManySmallFiles/1M/2_Sort_DefaultRAM`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 7.13 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/ManySmallFiles/1M/2_Sort_MidRAM_2GB`** | 8.97 s | 5.42 s | 5.46 s | 5.44 s | 6.89 s | 2.96 s | 🟢 **-67.0%** | 🟢 **+202.7%** | 🟢 **-24.9%** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/ManySmallFiles/1M/2_Sort_FullRAM_10GB`** | 9.04 s | 5.50 s | 5.35 s | 5.44 s | 7.76 s | 2.95 s | 🟢 **-67.3%** | 🟢 **+205.9%** | 🟢 **-26.2%** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/ManySmallFiles/1M/3_Stream_LowRAM_64MB`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 1.86 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/ManySmallFiles/1M/3_Stream_DefaultRAM`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 1.87 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/ManySmallFiles/1M/3_Stream_MidRAM_2GB`** | — | 4.25 s | 4.19 s | 4.22 s | 4.77 s | 1.87 s | 🟢 **-56.1%** | 🟢 **+127.6%** | 🟢 **-97.7%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/ManySmallFiles/1M/3_Stream_FullRAM_10GB`** | — | 4.27 s | 4.20 s | 4.20 s | 4.80 s | 1.86 s | 🟢 **-56.5%** | 🟢 **+130.0%** | 🟢 **-97.7%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/1M/1_MergeOnly_LowRAM_64MB`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 1.39 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/1M/1_MergeOnly_DefaultRAM`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 1.41 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/FewLargeFiles/1M/1_MergeOnly_MidRAM_2GB`** | 3.23 s | 3.11 s | 3.04 s | 3.08 s | 3.20 s | 1.43 s | 🟢 **-55.7%** | 🟢 **+125.8%** | 🟢 **-98.4%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/1M/1_MergeOnly_FullRAM_10GB`** | 3.13 s | 3.12 s | 3.06 s | 3.03 s | 3.18 s | 1.40 s | 🟢 **-55.5%** | 🟢 **+124.5%** | 🟢 **-98.4%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/1M/2_Sort_LowRAM_64MB`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 6.20 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 7.0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/1M/2_Sort_DefaultRAM`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 6.48 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/1M/2_Sort_MidRAM_2GB`** | 8.34 s | 4.71 s | 4.65 s | 4.68 s | 5.26 s | 2.46 s | 🟢 **-70.5%** | 🟢 **+238.8%** | 🟢 **-42.2%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/1M/2_Sort_FullRAM_10GB`** | 9.76 s | 4.80 s | 4.65 s | 4.70 s | 5.47 s | 2.48 s | 🟢 **-74.6%** | 🟢 **+293.5%** | 🟢 **-44.7%** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/FewLargeFiles/1M/3_Stream_LowRAM_64MB`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 1.47 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/1M/3_Stream_DefaultRAM`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 1.48 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/FewLargeFiles/1M/3_Stream_MidRAM_2GB`** | — | 3.47 s | 3.41 s | 3.43 s | 3.62 s | 1.49 s | 🟢 **-57.2%** | 🟢 **+133.6%** | 🟢 **-98.0%** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/FewLargeFiles/1M/3_Stream_FullRAM_10GB`** | — | 3.47 s | 3.42 s | 3.41 s | 3.64 s | 1.49 s | 🟢 **-57.2%** | 🟢 **+133.9%** | 🟢 **-98.0%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/4M/1_MergeOnly_LowRAM_64MB`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 5.51 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/4M/1_MergeOnly_DefaultRAM`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 5.46 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/4M/1_MergeOnly_MidRAM_2GB`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 5.50 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/4M/1_MergeOnly_FullRAM_10GB`** | 12.47 s | 12.63 s | 12.30 s | 12.20 s | 12.50 s | 5.53 s | 🟢 **-55.6%** | 🟢 **+125.5%** | 🟢 **-99.6%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/4M/2_Sort_LowRAM_64MB`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 24.45 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 375.5 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/4M/2_Sort_DefaultRAM`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 26.09 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 28.5 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/4M/2_Sort_MidRAM_2GB`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 27.19 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 375.5 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/4M/2_Sort_FullRAM_10GB`** | 33.14 s | 19.41 s | 18.96 s | 19.19 s | 19.37 s | 10.31 s | 🟢 **-68.9%** | 🟢 **+221.3%** | 🟢 **-45.6%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/4M/3_Stream_LowRAM_64MB`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 5.82 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | 🔥 Multi-cœur / GC actif |
| **`Release_Matrix/FewLargeFiles/4M/3_Stream_DefaultRAM`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 5.79 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/4M/3_Stream_MidRAM_2GB`** | — | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 💥 Limite RAM | 5.76 s | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 🚀 **Débloqué en v2** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Release_Matrix/FewLargeFiles/4M/3_Stream_FullRAM_10GB`** | — | 14.03 s | 13.57 s | 13.58 s | 13.75 s | 5.86 s | 🟢 **-58.3%** | 🟢 **+139.5%** | 🟢 **-99.5%** | 0 Mo | ⚡ Mono-cœur optimal |
| **`Engine_ManySmallFiles`** | — | — | — | — | — | 1.30 s | *N/A* | *N/A* | *N/A* | — | — |
| **`Engine_FewLargeFiles/InMemory_256MB`** | — | — | — | — | — | 136.13 ms | *N/A* | *N/A* | *N/A* | — | — |
| **`Engine_FewLargeFiles/SpillToDisk_15MB`** | — | — | — | — | — | 376.07 ms | *N/A* | *N/A* | *N/A* | — | — |
| **`Engine_MassiveFiles`** | — | — | — | — | — | 16.59 s | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_Append/MemoryStore/1000`** | — | — | — | — | — | 1.78 µs | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_Append/TempFileStore/1000`** | — | — | — | — | — | 1.28 ms | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_Append/MemoryStore/10000`** | — | — | — | — | — | 14.89 µs | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_Append/TempFileStore/10000`** | — | — | — | — | — | 7.45 ms | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_Append/MemoryStore/50000`** | — | — | — | — | — | 56.24 µs | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_Append/TempFileStore/50000`** | — | — | — | — | — | 34.66 ms | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_Each/MemoryStore/1000`** | — | — | — | — | — | 246 ns | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_Each/TempFileStore/1000`** | — | — | — | — | — | 1.45 ms | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_Each/MemoryStore/10000`** | — | — | — | — | — | 2.42 µs | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_Each/TempFileStore/10000`** | — | — | — | — | — | 13.76 ms | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_Each/MemoryStore/50000`** | — | — | — | — | — | 12.05 µs | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_Each/TempFileStore/50000`** | — | — | — | — | — | 65.93 ms | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_All/TempFileStore/1000`** | — | — | — | — | — | 1.59 ms | *N/A* | *N/A* | *N/A* | — | — |
| **`Store_All/TempFileStore/10000`** | — | — | — | — | — | 13.80 ms | *N/A* | *N/A* | *N/A* | — | — |
| **`HybridStore_Spillover/Items_5000`** | — | — | — | — | — | 4.81 ms | *N/A* | *N/A* | *N/A* | — | — |
| **`HybridStore_Spillover/Items_25000`** | — | — | — | — | — | 19.76 ms | *N/A* | *N/A* | *N/A* | — | — |
