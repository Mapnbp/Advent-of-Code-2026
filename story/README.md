# Story: Advent of Code 2026

This directory follows the narrative of Advent of Code 2026, keeping track of the setting, the problem the elves are trying to solve, and how each daily puzzle fits into the larger mission.

## Premise

Early December brings severe weather to the North Pole complex. Supply planes are grounded, leaving the workshops short on parts needed to finish Christmas presents on time. With air transport out of the question, the elves turn to an old backup plan hidden in a dusty shed on the outskirts of the complex: a giant Christmas train connected to an older rail network.

The mission has a strict deadline: return with the needed supplies by December 12.

## Chapters

### Day 1: Dusty Shed
In a dusty, cobweb-filled shed on the edge of the North Pole complex, the elves are preparing a giant Christmas train for immediate departure. Before the train can leave, they need to locate six remaining types of supplies stored across crates, tanks, boxes, and bins. The inventory records were lost, leaving only a raw list of numeric container IDs. First, we located the gizmos, contraptions, and apparatuses by finding the three most common IDs. Then, to help the elves track down the scarce thingamabobs, thingamajigs, and screws, we identified the three least common IDs so the train could finish loading.

### Day 2: Fulminating Farmland
The train reaches its first stop: a large farm that harvests thunder from passing storms while tending crops. Stepping away from the noisy crates being loaded, we meet elves working on a farming robot that follows a repeating six-color waypoint sequence (`roygbv`). Starting from a red waypoint, we first measure the distance of its original program, and then help the elves rearrange the existing instructions to maximize distance at every step despite their broken keyboard.

### Day 3: Foggy Forest
The train stops in a misty forest where the elves are collecting high-quality petrichor. To tell whether the forest is natural or an artificial plantation, we first scan a map of tree positions for grid-aligned squares formed by four trees at their corners, and then extend the search to detect squares at any rotation.

### Day 4: Perilous Pier
The train rolls to a stop at the top-secret North Pole container port in search of a shipment of parabolas. Storm damage has made the six-color shipping-container barcodes partially illegible (`?`), and the barcode printer charges per repeating instruction. First, we find the shortest repeating instruction sequence for each damaged barcode line; then, after learning the newlines were accidental, we strip all whitespace to compute the shortest instruction sequence for the entire concatenated giant barcode.

For the day-by-day progression, see the [Timeline](timeline.md).
