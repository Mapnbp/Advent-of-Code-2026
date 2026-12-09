# Timeline: Advent of Code 2026

A chronological log of locations, events, and techniques used across the 2026 edition.

| Day | Title | Location | Story Event | Algorithm or Technique |
| --- | --- | --- | --- | --- |
| 01 | Dusty Shed | Outskirts of the North Pole complex | Bad weather grounds supply planes. Elves uncover a giant Christmas train in an old shed and need to locate missing supplies before December 12. | Linear frequency counting and top-k selection |
| 02 | Fulminating Farmland | Storm-harvesting farm (first train stop) | Elves load thunder crates onto the train while we measure and then rearrange a waypoint-following farming robot's program to maximize travel distance. | O(1) lookup table and greedy color-group counting |
| 03 | Foggy Forest | Misty forest (second train stop) | Elves collect petrichor and check if the trees form grid-aligned or rotated squares from old plantations. | Heavy-light O(T*sqrt(T)) decomposition and canonical edge rotation |
| 04 | Perilous Pier | Top-secret North Pole container port (third train stop) | Elves hunt for a shipment of parabolas and reprint storm-damaged six-color container barcodes using the fewest repeating printer instructions. | 1-register SWAR + POPCNT bitmask folding, L1-resident AVX2 period filter, and exact O(n log n) NTT mod 998244353 |
