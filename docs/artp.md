# artp (interactive)

```
artp
```

You are asked for:

1. The repository owner and name.
2. A personal access token, only when the repository can't be listed
   anonymously (for example a private one). A token that works can be saved,
   encrypted with a password you choose, to `~/.artp/token.enc`; next time
   you only enter that password.

Then:

- Pick a release (arrow keys, `←`/`→` for pages).
- If it has several assets, tick the ones you want: `space` ticks, `a` ticks
  all, `enter` downloads. With nothing ticked, `enter` takes the highlighted one.
- Choose once whether to **save the files** to the current directory or
  **load them into Docker**; the choice applies to every asset in the batch.
- A failed download doesn't stop the rest. Failures are listed at the end.
- Afterwards you can pick another repository without restarting. `ctrl+c` quits at any point (`q` too, except while typing).

The token is kept in memory only, unless you choose to save it. Saved tokens
use Argon2id to derive an AES-256-GCM key from your password.
