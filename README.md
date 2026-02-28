# POC

## Why?

- I want to research how gomonkey style work without using it.

## Notes

- [Reference](https://gist.github.com/pboyd/1e1018de131e0f27a3bef1f377952c2e)

- time.Now inside `wrapper`
- time.Now inside `main`
- It is same pointer

```
inside: 4842912
main: 4842912
```

- MUST set WRITE flag before write to memory
- MUST disable inline function when build
- Linux: `MProtect`, Windows: `VirtualProtect`

## Monkey Patch vs Detour

- Monkey Patch (JMP+5) Replace original with JMP
- Detour (Libhook) JMP to Custom then call original
