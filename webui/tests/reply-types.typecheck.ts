// Purpose: Keep validated command-result presence precise without strengthening unknown operations.
// Pattern: Compile-only public transport assertions.
// Usage: bun run test:types checks these contracts; check and verify include that lane.
// Related: webui/src/shared/api/client.ts, webui/src/shared/api/reply.ts.
import { expectTypeOf } from 'bun:test';
import type { CommandJson, call, ReplyJson } from '@/shared/api';

type StateCommand = Required<Pick<CommandJson, 'state'>>;

type Reply = Awaited<ReturnType<typeof call<StateCommand>>>;
expectTypeOf<Reply['state']>().toEqualTypeOf<NonNullable<ReplyJson['state']>>();
expectTypeOf<Reply['history']>().toEqualTypeOf<ReplyJson['history']>();

type UnknownReply = Awaited<ReturnType<typeof call<CommandJson>>>;
type AlternativeCommand = StateCommand | Required<Pick<CommandJson, 'resources'>>;
type AlternativeReply = Awaited<ReturnType<typeof call<AlternativeCommand>>>;
expectTypeOf<UnknownReply['state']>().toEqualTypeOf<ReplyJson['state']>();
expectTypeOf<AlternativeReply['state']>().toEqualTypeOf<ReplyJson['state']>();
expectTypeOf<AlternativeReply['resources']>().toEqualTypeOf<ReplyJson['resources']>();
