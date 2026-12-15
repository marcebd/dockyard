# Hints (read only the one you need)

<details><summary>Docks level 1</summary>

Imagine walking through the day minute by minute. At any moment, how many trucks
are at the docks? The answer is the highest that count ever gets. You don't need
every minute: only the moments when something starts or ends. Sort those moments.
Careful with a start and an end at the same time: which should you count first?
</details>

<details><summary>Docks level 2</summary>

Go through bookings in order of start time. Keep track of when each dock becomes
free. For a new booking, reuse any dock that's free by its start; else open a new
one. Which dock should you look at first so this stays fast? (Go has
`container/heap`.)
</details>

<details><summary>Docks level 3</summary>

Same walk as level 1, but remember the time when the count reached its highest,
and the time it next dropped. Trap: when one truck leaves at 10:00 and another arrives at 10:00, the count never really dropped. Finish all events at one time before you compare.
</details>

<details><summary>Packing level 2</summary>

If total volume is 23 and each container holds 10, you need at least 3. Round up.
</details>

<details><summary>Packing level 3</summary>

Try container size 10 and six or seven shipments. Look for a case where one big
item "wastes" a gap that two medium items could have filled perfectly.
</details>
