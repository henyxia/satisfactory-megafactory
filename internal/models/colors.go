package models

// itemColors holds the color of each item as it looks in the game, for port
// maps and swatches. Items of the same real color (the many grey metal
// parts) are nudged apart in shade or tint so neighbours stay apart on a
// map. No color is lighter than #d8d8d8, so a filled slot never looks free.
//
// Entries marked "guess" are best guesses: correct them freely.
var itemColors = map[string]string{
	// ores and raw resources
	"Limestone":         "#c4b48a",
	"Iron Ore":          "#8c5a4b",
	"Copper Ore":        "#c0704f",
	"Caterium Ore":      "#c9a03a",
	"Coal":              "#2e2e2e",
	"Raw Quartz":        "#d47fb4",
	"Sulfur":            "#ddcf36",
	"Bauxite":           "#b0523e",
	"SAM":               "#8648cf",
	"Uranium":           "#66c832",
	"Leaves":            "#5c9a3a",
	"Mycelia":           "#a88fb0", // guess
	"Flower Petals":     "#d8507a",
	"Wood":              "#8a5a30",
	"Hatcher Protein":   "#a0507a",
	"Hog Protein":       "#a8604f",
	"Spitter Protein":   "#b85a3a",
	"Stinger Protein":   "#7a5f9a",
	"Alien Protein":     "#9b4f8f",
	"Alien DNA Capsule": "#b86fae",

	// ingots and refined materials
	"Iron Ingot":          "#7b828c",
	"Copper Ingot":        "#c8743a",
	"Caterium Ingot":      "#e0b030",
	"Steel Ingot":         "#4e5560",
	"Aluminum Ingot":      "#a8b2ba",
	"Ficsite Ingot":       "#d9952e",
	"Concrete":            "#a9a69d",
	"Quartz Crystal":      "#e09ac4",
	"Silica":              "#bdbab3",
	"Copper Powder":       "#b5643a",
	"Polymer Resin":       "#5e5a66", // guess
	"Petroleum Coke":      "#3c3a38",
	"Aluminum Scrap":      "#8e979e",
	"Compacted Coal":      "#22252c",
	"Biomass":             "#6c8a3a",
	"Solid Biofuel":       "#3f7f2f",
	"Black Powder":        "#2a2a2a",
	"Smokeless Powder":    "#b0463a", // guess
	"Diamonds":            "#8cd4e4",
	"Time Crystal":        "#3fb6d6",
	"Dark Matter Crystal": "#c05fc8",

	// fluids and gases
	"Water":                   "#3a8fd9",
	"Crude Oil":               "#1f1f22",
	"Heavy Oil Residue":       "#6b2d6b",
	"Fuel":                    "#e0952b",
	"Liquid Biofuel":          "#4f9a35",
	"Turbofuel":               "#c23a2e",
	"Alumina Solution":        "#b6bcc0",
	"Sulfuric Acid":           "#d2cf3a",
	"Nitric Acid":             "#cfc488",
	"Dissolved Silica":        "#c4b4cc", // guess
	"Nitrogen Gas":            "#8c9aa8",
	"Rocket Fuel":             "#e0622e",
	"Ionized Fuel":            "#e8a84a", // guess
	"Dark Matter Residue":     "#b04fc0",
	"Excited Photonic Matter": "#d8c070", // guess

	// packaged fluids: the fluid's color, a shade darker
	"Empty Canister":             "#a0a4a8",
	"Empty Fluid Tank":           "#858c94",
	"Packaged Water":             "#2f78c0",
	"Packaged Oil":               "#2c2c31",
	"Packaged Heavy Oil Residue": "#5a265a",
	"Packaged Fuel":              "#c6821f",
	"Packaged Liquid Biofuel":    "#438a2c",
	"Packaged Turbofuel":         "#a63226",
	"Packaged Alumina Solution":  "#9da4a9",
	"Packaged Sulfuric Acid":     "#b8b530",
	"Packaged Nitric Acid":       "#b5aa72",
	"Packaged Nitrogen Gas":      "#76848f",
	"Packaged Rocket Fuel":       "#c4522a",
	"Packaged Ionized Fuel":      "#cc9038", // guess
	"Pressure Conversion Cube":   "#5f7890",

	// iron and steel parts: greys nudged apart
	"Iron Rod":                "#6c747e",
	"Screws":                  "#979ea6",
	"Iron Plate":              "#86909b",
	"Reinforced Iron Plate":   "#5b6571",
	"Steel Pipe":              "#535a62",
	"Steel Beam":              "#3d4652",
	"Encased Industrial Beam": "#8d8b84",
	"Modular Frame":           "#6f6a63",
	"Heavy Modular Frame":     "#363b42",
	"Fused Modular Frame":     "#4a7d8c",
	"Iron Rebar":              "#656b72",

	// aluminum and ficsite parts
	"Alclad Aluminum Sheet": "#9eb0bf",
	"Aluminum Casing":       "#8aa0b2",
	"Ficsite Trigon":        "#d4862a",

	// copper and caterium parts
	"Copper Sheet": "#d07a48",
	"Wire":         "#d88a4c",
	"Cable":        "#4a3a32",
	"Quickwire":    "#e2b444",

	// oil products
	"Plastic": "#5a9fd6",
	"Rubber":  "#2e2e33",
	"Fabric":  "#4b4a8f",

	// industrial parts
	"Rotor":          "#a8673c",
	"Stator":         "#8c6a50",
	"Motor":          "#9a5f3a",
	"Battery":        "#4e9f6a", // guess
	"Heat Sink":      "#7a95a8",
	"Cooling System": "#3e7fb8",
	"Turbo Motor":    "#3b5fa8",

	// electronics
	"Circuit Board":            "#2f8a3e",
	"AI Limiter":               "#3a9a7a", // guess
	"High-Speed Connector":     "#4a6fb0", // guess
	"Computer":                 "#2f4a3a", // guess
	"Supercomputer":            "#2a5a7a",
	"Radio Control Unit":       "#a06030", // guess
	"Crystal Oscillator":       "#c07aa8",
	"Superposition Oscillator": "#6f5fd0",
	"Neural-Quantum Processor": "#4f4fc0",

	// SAM, quantum and alien tech
	"Reanimated SAM":     "#7a3fc0",
	"SAM Fluctuator":     "#9a5fd8",
	"Singularity Cell":   "#5a2f7a",
	"Alien Power Matrix": "#8f3fa8",

	// nuclear
	"Uranium Fuel Rod":            "#4fbf2f",
	"Encased Uranium Cell":        "#3f9f2a",
	"Electromagnetic Control Rod": "#7a8a96",
	"Non-Fissile Uranium":         "#8aa84a",
	"Uranium Waste":               "#5a7a2a",
	"Plutonium Pellet":            "#c85a3a", // guess
	"Encased Plutonium Cell":      "#a8482e", // guess
	"Plutonium Fuel Rod":          "#b83a2a", // guess
	"Plutonium Waste":             "#7a3a2a", // guess
	"Ficsonium":                   "#c070d8", // guess
	"Ficsonium Fuel Rod":          "#a050c0", // guess

	// equipment, ammo and consumables
	"Gas Filter":            "#9aa2a8",
	"Iodine-Infused Filter": "#9a4f9a", // guess
	"Color Cartridge":       "#c03fa0",
	"Beacon":                "#e8a02a",
	"Stun Rebar":            "#4a7ad0", // guess
	"Shatter Rebar":         "#8a8f96", // guess
	"Explosive Rebar":       "#c03a2a", // guess
	"Rifle Ammo":            "#c89a3a", // guess
	"Homing Rifle Ammo":     "#4a8ad0", // guess
	"Turbo Rifle Ammo":      "#d0602a", // guess
	"Nobelisk":              "#c8a030", // guess
	"Gas Nobelisk":          "#8ab03a", // guess
	"Pulse Nobelisk":        "#3a9ad0", // guess
	"Cluster Nobelisk":      "#d07a2a", // guess
	"Nuke Nobelisk":         "#5aa82a", // guess
	"Portable Miner":        "#c8822a", // guess

	// collectibles
	"Blue Power Slug":   "#3a8ad8",
	"Yellow Power Slug": "#e0c030",
	"Purple Power Slug": "#9a4fd0",
	"Power Shard":       "#3fa8e0",
	"FICSIT Coupon":     "#e08a2a", // guess

	// space elevator parts
	"Smart Plating":             "#7f8a96", // guess
	"Versatile Framework":       "#8a7a5a", // guess
	"Automated Wiring":          "#c07a3a", // guess
	"Modular Engine":            "#5a6a7a", // guess
	"Adaptive Control Unit":     "#3a7a6a", // guess
	"Assembly Director System":  "#4a5aa0", // guess
	"Magnetic Field Generator":  "#6a4aa0", // guess
	"Thermal Propulsion Rocket": "#c0502a", // guess
	"Nuclear Pasta":             "#7ab83a", // guess
	"Biochemical Sculptor":      "#a04a8a", // guess
	"Ballistic Warp Drive":      "#5a3aa0", // guess
	"AI Expansion Server":       "#2a6a8a", // guess
}

// TrueColor returns the in-game color of an item by name, if known.
func TrueColor(name string) (string, bool) {
	c, ok := itemColors[name]
	return c, ok
}
