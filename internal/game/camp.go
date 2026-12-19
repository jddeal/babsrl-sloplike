package game

func (g *Game) Level() int            { return g.level }
func (g *Game) ExitLeadsToCamp() bool { return g.level == 1 }

func (g *Game) enterBanditCamp() {
	g.level = 2
	g.Player, g.Exit = pt(7, 18), pt(Width-1, 18)
	g.Enemies, g.Target = nil, nil
	g.Ground, g.magazines, g.ChemLights = nil, nil, nil
	g.Corpses = [Height][Width]string{}
	g.Blood = [Height][Width]uint8{}
	g.Flames, g.Smoke, g.clouds = [Height][Width]uint8{}, [Height][Width]uint8{}, nil
	g.surveyed, g.waitSight = [Height][Width]float64{}, 0
	g.LastNoise, g.HoldingBreath = 0, false
	g.CancelThrow()

	for y := range g.Map {
		for x := range g.Map[y] {
			tile := Grass
			switch {
			case abs(y-18) <= 1:
				tile = Road
			case (y < 5 || y > 30) && g.rng.Intn(5) == 0:
				tile = Tree
			case g.rng.Intn(4) == 0:
				tile = Sedge
			}
			g.Map[y][x] = tile
		}
	}
	g.warehouse(pt(28, 4), pt(44, 13), pt(35, 13))
	g.warehouse(pt(49, 22), pt(65, 30), pt(55, 22))
	for _, p := range []Point{pt(20, 16), pt(21, 16), pt(32, 20), pt(33, 20), pt(47, 15), pt(47, 16), pt(60, 19), pt(61, 19)} {
		g.Map[p.Y][p.X] = RustedVehicle
	}
	g.Map[17][40] = Campfire
	for _, p := range []Point{pt(22, 18), pt(30, 17), pt(38, 16), pt(42, 18), pt(51, 19), pt(59, 25)} {
		weapon := catalog.enemies["bandit"].weapon
		if p.X >= 40 {
			weapon = Carbine
		}
		g.spawnEnemy(p, spawnInfo{Enemy: "bandit", weapon: weapon})
	}
	stash := pt(41, 7)
	g.Map[stash.Y][stash.X] = Stash
	g.place(stash, Carbine, 1)
	g.storeMagazine(stash, Carbine, Carbine.Info().Magazine)
	g.place(stash, Rounds, 24)
	g.place(stash, Vest, 1)
	g.place(stash, Medkit, 2)
	g.place(stash, RDG5, 2)
	g.relight()
	g.log("Bandit camp. Search the warehouses or head for the eastern exit.")
}

func (g *Game) warehouse(from, to, door Point) {
	for y := from.Y; y <= to.Y; y++ {
		for x := from.X; x <= to.X; x++ {
			tile := WarehouseFloor
			if x == from.X || x == to.X || y == from.Y || y == to.Y {
				tile = Wall
			}
			g.Map[y][x] = tile
		}
	}
	g.Map[door.Y][door.X] = Door
	g.Map[from.Y+2][from.X+2] = Crate
	g.Map[to.Y-2][to.X-3] = Crate
}
