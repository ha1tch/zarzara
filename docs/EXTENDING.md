# Extending Varvara

Status: proposal. Nothing here is implemented.

## Rules

1. Stock ROMs must behave identically unless they opt in.
2. Devices add hardware. CPU escapes add instructions.
3. Profiles: `varvara` (default, strict) and `zarzara` (extensions available).
4. Discovery comes first. Slot `0xe0` will report an identifier, version and
   feature bits, and expose extension registers through an index/data pair.
   Slot `0xd0`, the other reserved device, is left for others.
5. Prefer standard mechanisms, such as `System/expansion` banks.

## CPU escapes

`POP` in keep mode changes nothing: `POPk` (`82`), `POP2k` (`a2`), `POPkr`
(`c2`) and `POP2kr` (`e2`). Stock Uxn therefore ignores any run of them.

    e2 82 s1 s2    prefix POP2kr POPk, then two selectors from {82, a2, c2, e2}

This gives 16 operations, numbered 4 x i(s1) + i(s2), where i is the position in
that list. The prefix did not occur in the 32 ROMs scanned (43,624 bytes),
whereas `82 82` occurred 156 times.

All 16 are **unassigned**.

- An escape that changes the stacks leaves a stock emulator in a different state,
  so ROMs must check discovery first. Only ignorable hints may skip the check.
- `uxngo` will need an optional hook on keep-mode `POP`, unset in `varvara`.
- Measure the hook's cost with benchmark ROMs before adopting it.

## Test

Every ROM we have must render the same under both profiles with nothing enabled.
