# Hosting Kalyria at sfworthreading.com/kalyria

Kalyria is one file, the program itself, and one SQLite database. It runs on the same DreamHost VPS as X-Satellite, set up the same way: the program listens only to the machine itself, and Apache passes `https://sfworthreading.com/kalyria/` on to it.

## Deploying

From this repository, on a computer whose SSH key the server knows:

```bash
deploy/deploy.sh
```

The same command does the first installation and every update. It runs the tests, builds the program, copies it to the server, backs up the games, swaps in the new version, and checks that the public address shows the sign-in page. If the new version does not start, the previous one is put back.

An update restarts the server, which takes a few seconds. Games are saved after every order, so nothing is lost except a year that is half played: that game goes back to the spring of the year.

## What is where on the server

| Place | What it is |
| --- | --- |
| `~/kalyria/kalyria` | The program. `kalyria.previous` is the version before it. |
| `~/kalyria/kalyria.env` | Settings, readable only by the account that owns it. |
| `~/kalyria/saves/kalyria.db` | Accounts and games. |
| `~/kalyria/backups/` | A copy of the database from each of the last ten updates. |
| `~/kalyria/kalyria.log` | The log. |
| `~/kalyria/restart.sh` | Starts or restarts the server. cron runs it after a reboot, and every five minutes to start the server if it has stopped. |
| `~/sfworthreading.com/kalyria/.htaccess` | Tells Apache to pass requests on. |

## Settings

The first installation writes `kalyria.env`, taking the Resend key from X-Satellite's settings on the server. After changing it, run `~/kalyria/restart.sh`.

| Setting | Meaning |
| --- | --- |
| `ADDR` | Where the program listens. Port 3001, because X-Satellite has 3000 and the SFWR admin 8080. The port is also in `.htaccess`. |
| `PUBLIC_BASE_URL` | Where players find the game. Setting it is what turns on signing in. |
| `RESEND_API_KEY` | The key of the mail service. |
| `MAX_PLAYERS` | How many people may play at once. 300. |
| `GOMEMLIMIT` | The memory the program tries to stay under. |
| `MAIL_FROM` | The sender of the sign-in emails. Its domain must be verified in Resend. |

## Signing in

Anyone with an email address can sign in and play; there is no waiting list. At most 5 links an hour (10 a day) go to one address, 10 an hour to one asker, and 60 a day in all, because Resend's allowance is shared with X-Satellite. No more than 40 of the 60 may be waiting on addresses that have no account, so a flood of made-up addresses cannot use up the links that players need. The limits are at the top of `internal/store/store.go`.

## Protection from over-use

The numbers are at the top of `internal/web/limits.go`. A person playing as fast as the keys allow does not meet them.

- One player may make 4 requests a second, with 120 saved up, and start a new game every 5 minutes, with 20 saved up.
- One network address may make 30 requests a second, with 300 saved up, signed in or not.
- `MAX_PLAYERS` people may play at once. Someone who has done nothing for 10 minutes no longer counts. When the game is full, others can sign in and see their list of games, and are asked to come back in a few minutes.
- Only a few requests are worked on at a time. The rest wait up to 5 seconds, then are told that the server is busy.
- At most 3 games a player, and twice `MAX_PLAYERS` in all, are held in memory. The rest are in the database.
- No new games are begun once the database reaches 1 GB, so that it cannot fill the disk.
- Search engines are asked to stay away, and nothing but the sign-in page can be seen without signing in.

In a test on two processors, 300 people playing briskly were answered within a hundredth of a second or so, using about 60 MB of memory. With 1000 the processors were fully used and answers took up to a second.

None of this can stop an attack so large that it fills the network connection or keeps Apache itself busy. That is for DreamHost, or for a service such as Cloudflare in front of the whole site.

The database is in WAL mode, so a backup or a report can read it while games are being saved. The program itself uses one connection, and saves take turns. A save takes well under a millisecond.

## Everyday tasks

```bash
ssh sfworthreadingadmin@sfworthreading.com
tail ~/kalyria/kalyria.log                                   # see what it has been doing
~/kalyria/restart.sh                                         # restart it
sqlite3 ~/kalyria/saves/kalyria.db ".backup 'games.db'"      # back up the games while it runs
```

To try signing in on your own computer, without sending mail (the link is printed in the terminal):

```bash
PUBLIC_BASE_URL=http://127.0.0.1:8080/kalyria go run ./cmd/kalyria --web --save-dir /tmp/kalyria-test
```

Then open http://127.0.0.1:8080/kalyria/.
