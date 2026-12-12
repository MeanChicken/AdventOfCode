package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

type LightController struct {
	Lights map[string]*Light
}

func (lc *LightController) AssignID(id string) *Light {
	if lc.Lights == nil {
		lc.Lights = make(map[string]*Light)
	}

	if lc.Lights[id] == nil {
		lc.Lights[id] = &Light{
			ID: id,
		}
	}

	return lc.Lights[id]
}

func (lc *LightController) RemoveNode(id string) {
	lightToRemove := lc.Lights[id]
	if lightToRemove != nil {
		// Remove the light reference from ít's neighbouring nodes
		for _, light := range lc.Lights[id].ConnectedLights {
			light.RemoveConnection(lightToRemove)
		}

		delete(lc.Lights, id)
	}
}

type Light struct {
	ID              string
	ConnectedLights []*Light
}

func (light *Light) AddConnection(other *Light) {
	for _, connected := range light.ConnectedLights {
		if connected.ID == other.ID {
			return
		}
	}

	light.ConnectedLights = append(
		light.ConnectedLights, other,
	)
}

func (light *Light) RemoveConnection(other *Light) {
	for i, connected := range light.ConnectedLights {
		if connected.ID == other.ID {
			// Remove Node
			light.ConnectedLights = slices.Delete(
				light.ConnectedLights, i, i+1,
			)
			break
		}
	}
}

func (light *Light) isCorner() bool {
	return len(light.ConnectedLights) == 2
}

func (light *Light) isEdge() bool {
	return len(light.ConnectedLights) == 3
}

func main() {
	file, err := os.Open("../task/input.txt")
	if err != nil {
		panic(err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)
	controller := LightController{}

	for scanner.Scan() {
		line := scanner.Text()

		if strings.TrimSpace(line) == "" {
			continue
		}

		parts := strings.SplitN(line, "-", 2)

		if len(parts) != 2 {
			fmt.Printf("Invalid line: %s\n", line)
			continue
		}

		primaryLight := controller.AssignID(parts[0])
		connectedIDs := strings.Split(parts[1], ",")

		for _, id := range connectedIDs {
			otherLight := controller.AssignID(id)

			primaryLight.AddConnection(otherLight)
			otherLight.AddConnection(primaryLight)
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	maxAttempts := 2000
	for i := 0; len(controller.Lights) > 1 && i < maxAttempts; i++ {
		{
			if i == maxAttempts {
				fmt.Printf("Failed to find center\n")
				fmt.Printf("Remaining lights: %d\n", len(controller.Lights))
			}

			toRemove := []*Light{}
			for _, light := range controller.Lights {
				if light.isCorner() || light.isEdge() {
					toRemove = append(toRemove, light)
				}
			}

			for _, light := range toRemove {
				controller.RemoveNode(light.ID)
			}
		}
	}

	for _, light := range controller.Lights {
		fmt.Printf("Light: %s\n", light.ID)
	}
}
