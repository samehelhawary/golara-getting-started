# Getting Started with Golara: a help desk

The code of the video series "Getting Started with Golara". We build one
application from the first command to production: a help desk where customers
send tickets, agents answer them, and managers watch the deadlines.

Every video is **one commit** with **one tag**, so you can open the code of any
episode.

You need [Docker](https://docs.docker.com/get-docker/), [Go](https://go.dev/dl/),
git and the golara tool:

```sh
go install github.com/samehelhawary/golara-framework/cmd/golara@latest
```

## Open an episode

Commit your own changes first, then pick a tag:

```sh
git switch --detach ep-01        # the code at the end of episode 1
```

The first time, and whenever you open another episode:

```sh
cp .env.example .env                        # the settings (replaces yours)
golara dock up -d --build --remove-orphans  # start what this episode needs
golara dock app key:generate                # your own secret key
golara dock npm ci                          # the packages for CSS and JavaScript
golara dock npm run build
golara dock app migrate:fresh --seed        # a new database (deletes the old data)
```

Open <http://localhost:8000>.

Other useful commands:

```sh
git diff ep-01 ep-02             # what one episode changed
git switch -c my-work ep-01      # continue from an episode yourself
git switch main                  # back to the newest episode
```
