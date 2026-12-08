const std = @import("std");

const Puzzle = struct { name: []const u8, run: *const fn () void };
const puzzles = [_]Puzzle{
    .{ .name = "advant-of-code/day1/p1", .run = @import("./advant-of-code/day1/p1.zig").solve },
    // .{ .name = "advant-of-code - day 1 - part 1", .run = @import("./advant-of-code/day1/p1.zig").solve },
};

pub fn main(init: std.process.Init) !void {
    std.debug.print("\n---- Zig Puzzles ----\n", .{});

    const args = try init.minimal.args.toSlice(init.arena.allocator());

    if (args.len < 2) {
        for (puzzles) |p| {
            std.debug.print("== {s}\n", .{p.name});
            p.run();
        }
        return;
    }

    for (puzzles) |p| {
        if (std.mem.eql(u8, p.name, args[1])) {
            return p.run();
        }
    }

    std.debug.print("unknown puzzle: {s}\n", .{args[1]});
    return error.UnknownPuzzle;
}
