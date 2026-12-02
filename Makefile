init:
	for folder in day*; do \
		touch $$folder/input.txt; \
		touch $$folder/part1_example.json;\
		touch $$folder/part2_example.json;\
	done

day-%:
	go test ./day$* -v
