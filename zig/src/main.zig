const std = @import("std");
const puzzles = @import("puzzles.zig").puzzles;

// const Puzzle = struct { name: []const u8, run: *const fn () void };
// const puzzles = [_]Puzzle{
//     .{ .name = "advant-of-code/day1/p1", .run = @import("./advant-of-code/day1/p1.zig").solve },
//     // .{ .name = "advant-of-code - day 1 - part 1", .run = @import("./advant-of-code/day1/p1.zig").solve },
// };

fn forEachField(comptime fields: anytype, comptime path: []const u8) void {
    inline for (@typeInfo(@TypeOf(fields)).@"struct".field_names) |f| {
        const val = @field(fields, f);
        const p = path ++ "/" ++ f;
        // std.debug.print("{s}: {s}\n", .{ path, f });

        if (@typeInfo(@TypeOf(val)) == .@"struct") {
            forEachField(val, p);
            continue;
        }

        std.log.info("{s}", .{p});
        val.solve();
    }
}

pub fn main(init: std.process.Init) !void {
    std.debug.print("\n---- Zig Puzzles ----\n", .{});

    const args = try init.minimal.args.toSlice(init.arena.allocator());
    _ = args;

    forEachField(puzzles, "");

    // inline for (@typeInfo(@TypeOf(puzzles)).@"struct".field_names) |f| {
    //     std.debug.print("field: {s}", .{f});
    // }

    // if (args.len < 2) {
    //     for (puzzles) |p| {
    //         std.debug.print("== {s}\n", .{p.name});
    //         p.run();
    //     }
    //     return;
    // }
    //
    // for (puzzles) |p| {
    //     if (std.mem.eql(u8, p.name, args[1])) {
    //         return p.run();
    //     }
    // }

    // std.debug.print("unknown puzzle: {s}\n", .{args[1]});
    // return error.UnknownPuzzle;
    return;
}
