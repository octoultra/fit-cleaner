# fit-cleaner

A command-line tool that removes GPS anomalies, spikes, and teleport jumps from `.fit` activity files (Garmin, Wahoo, and similar GPS watches/computers).

Free to use, fork, and do whatever you want with — see [LICENSE](LICENSE) (MIT).

## What it does

GPS tracks sometimes contain bad data: a satellite lock drops for a while and reacquires kilometers away, a single fix spikes off to an impossible location, or the recorded speed/acceleration briefly goes physically impossible. Left alone, these show up as jagged spikes or long straight "teleport" lines across the map when you view the activity.

fit-cleaner decodes the file, runs a set of anomaly detectors over the record stream, and writes out a cleaned copy with the bad records removed:

- **Speed** — implausible instantaneous speed for the activity type
- **Acceleration** — implausible speed change over a short window
- **Jump** — large position jump in a very short time
- **Return jump** — an out-and-back teleport pattern (A → far away → back near A)
- **Bearing** — an impossible direction change in a short time
- **Timestamp** — duplicate or out-of-order timestamps, large time gaps
- **Freeze** — GPS position stuck while other signals (cadence/speed) indicate movement
- **Distance** — recorded cumulative distance going backwards

Flagged records are grouped into segments and expanded outward until the track is physically plausible again on both sides. Stretches with no GPS fix at all (dropouts) are handled separately: the track is split into internally-consistent runs, and only the largest run is kept — so a GPS dropout that reacquires somewhere impossible doesn't get silently stitched into the track as a straight line.

## Install / build

```sh
go build -o fit-cleaner ./cmd/fit-cleaner
```

Requires Go 1.25+.

## Usage

```sh
./fit-cleaner -i activity.fit
```

This writes `activity-clean.fit` next to the input file.

### Flags

| Flag        | Default              | Description                                      |
|-------------|-----------------------|---------------------------------------------------|
| `-i`        | *(required)*          | Input `.fit` file                                  |
| `-o`        | `<input>-clean.fit`   | Output path                                        |
| `-profile`  | `auto`                | Activity profile: `auto`, `run`, `ride`, `walk`    |
| `-dry-run`  | `false`               | Analyze only, don't write an output file           |
| `-json`     | `false`               | Print a JSON report instead of writing output      |
| `-verbose`  | `false`               | Print a human-readable analysis report             |
| `-config`   | *(none)*               | Path to a YAML config overriding the defaults      |

With `-profile auto` (the default), fit-cleaner tries to detect the sport from the file's Session/Lap data; if that fails it falls back to `run`-tuned thresholds.

### Examples

```sh
# Clean a run, writing to a specific output path
./fit-cleaner -i ride.fit -o ride-clean.fit -profile ride

# See what would be removed without writing anything
./fit-cleaner -i activity.fit -dry-run -verbose

# Get a machine-readable summary
./fit-cleaner -i activity.fit -json
```

### Custom thresholds

```yaml
# config.yaml
profile: run
speed:
  warning: 8    # m/s
  error: 12     # m/s
jump:
  distance: 120 # meters
segment:
  merge_gap: 3  # records
```

```sh
./fit-cleaner -i activity.fit -config config.yaml
```

Any field left out of the YAML file falls back to the selected profile's default.

## Known limitations

- Lap/Session/Activity aggregate fields (total distance, average speed, etc.) are not recalculated after cleaning — only per-record distance/speed and Lap/Session start/end positions are updated. Downstream tools that read the aggregate summary fields instead of the record stream may still show pre-clean numbers.
- If a file contains more than one large, mutually irreconcilable GPS region (e.g., two genuinely separate activities spliced together), fit-cleaner keeps only the single largest self-consistent run and discards the rest.

## License

MIT — see [LICENSE](LICENSE). Use it, fork it, modify it, ship it, whatever.
