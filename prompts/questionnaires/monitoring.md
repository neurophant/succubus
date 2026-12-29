### How the run is watched

1. How is the run watched? The listener of the management reports it either way: /metrics for
   a collector and /stats.json for whoever reads.
   - a) By the stack out of the box: a collector, a dashboard and an alert manager beside the
     tarpit.
   - b) By a collector and a dashboard of our own: the tarpit joins them.
   - c) Without a collector: the log and /stats.json, and an alarm sent from the log.
   - d) Your own answer.
2. Where does an alarm go when a double is touched?
   - a) To the dashboard and the log alone.
   - b) To an address that takes a POST: write the address.
   - c) To the receiver of our alert manager: write it.
   - d) Your own answer.
