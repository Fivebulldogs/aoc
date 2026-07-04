from collections import deque
from dataclasses import dataclass
from functools import cache

def read_input():
    lines = []
    with open("input") as f:
        line = f.readline()
        while line:
            lines.append(line.strip())
            line = f.readline()
    return  lines

lines = read_input()

@dataclass
class Machine:
    lights: str
    buttons: list[str]

def parse(lines):
    machines: list[Machine] = []
    for line in lines:
        lights = line.split("]")[0][1:]
        button_strs = line.split(" ")[1:-1]
        buttons: list[str] = []
        for button_str in button_strs:
            buttons.append(button_str.replace(",", "").replace("(","").replace(")",""))
        m = Machine(lights, buttons)
        machines.append(m)
    return machines

machines = parse(lines)

@dataclass
class Node:
    lights: str
    button: str | None
    depth: int

def empty_lights(lights: str) -> str:
    return "".join(['.' for i in range(len(m.lights))])

@cache
def push_button(button: str, lights: str) -> str:
    new_lights = ""
    for i, l in enumerate(lights):
        light_found = False
        for b in button:
            if int(b) == i:
                new_lights += "." if lights[int(b)] == '#' else "#"
                light_found = True
                break
        if not light_found:
            new_lights += l
    return new_lights

result = 0
for m in machines:
    h = []
    nodes_to_process = deque(h)
    min_match_depth = 1e6
    depth = 0
    # must clear the cache for every machine
    push_button.cache_clear()

    nodes_to_process.append(Node(empty_lights(m.lights), None, 0))
    while True:
        try:
            node = nodes_to_process.popleft()
        except IndexError:
            break
        if node.depth+1 >= min_match_depth:
            continue
        for button in m.buttons:
            new_lights = push_button(button, node.lights)
            if new_lights == m.lights:
                min_match_depth = node.depth+1
                print("Found match at depth", min_match_depth)
                result += min_match_depth
                break
            new_node = Node(new_lights, button, node.depth+1)
            nodes_to_process.append(new_node)
print("Result:", result)