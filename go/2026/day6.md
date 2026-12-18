Thoughts:
- We need to find the middle light. That will definitely be one with 4 connections. 
- Corners are lights with 2 connections or fewer. 
- The "unfolding" is probably a red herring; there is no direction included in the connectivity matrix.

we could start at the corners and BFS to find the distance to every point from there. Do that for 3+ corners and the middle light should have the highest total distance from all of them.

