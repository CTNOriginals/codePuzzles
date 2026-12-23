include .make/main.mk

.PHONY: go c zig watch

go: ##@run Run the golang program, a="args..."
	@cd ./go &&\
	wgo run . $(a)

c: ##@run Run c
	wgo -cd ./c -xfile .exe gcc ./main.c :: ./a.exe

zig: ##@run Run zig puzzles, or pass a="puzzleName..." to run specific puzzles
	@cd ./zig && \
		echo ------------------ && \
		echo && \
		zig build run -- $(a)

watch: ##@run Run t="arg" with wgo
	wgo -file .$(t) $(MAKE) $(t)
	
