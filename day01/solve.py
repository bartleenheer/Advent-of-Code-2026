import math

print(math.prod((ordered := [x[1] for x in sorted([(sum(1 for sum_line in [int(input_line) for input_line in open("input.txt")] if sum_line == line),line,)for line in {int(input_line) for input_line in open("input.txt")}])])[-3:]))
print(math.prod(ordered[:3]))