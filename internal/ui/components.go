package ui

import (
	"image/color"

	"gioui.org/f32"

	"dot/internal/document"
	"dot/internal/ink"
)

// Built-in UML and System Design components for the Stickers & Components
// panel. Each component is made of native dot! strokes and text elements,
// so once dropped onto the page it is fully editable, scalable, and
// connectable with arrows.

var (
	compStroke = color.NRGBA{0x1e, 0x29, 0x3b, 0xff}
	compFill   = color.NRGBA{0xf8, 0xfa, 0xfc, 0xff}
	compAccent = color.NRGBA{0x63, 0x66, 0xf1, 0xff}
	compSoft   = color.NRGBA{0xee, 0xf2, 0xff, 0xff}
	compWarm   = color.NRGBA{0xfe, 0xf3, 0xc7, 0xff}
	compGreen  = color.NRGBA{0xdc, 0xfc, 0xe7, 0xff}
	compCyan   = color.NRGBA{0xe0, 0xf2, 0xfe, 0xff}
)

func compBox(x0, y0, x1, y1 float32, fill, stroke color.NRGBA, dashed bool) *document.Stroke {
	s := &document.Stroke{
		Tool:   document.ToolPen,
		Color:  stroke,
		Fill:   fill,
		Width:  1.6,
		Points: ink.Build(ink.Rect, f32.Pt(x0, y0), f32.Pt(x1, y1)),
	}
	if dashed {
		s.Style = document.StyleDashed
	}
	return s
}

func compLine(x0, y0, x1, y1 float32, col color.NRGBA, dashed bool) *document.Stroke {
	s := &document.Stroke{
		Tool:   document.ToolPen,
		Color:  col,
		Width:  1.5,
		Points: []f32.Point{f32.Pt(x0, y0), f32.Pt(x1, y1)},
	}
	if dashed {
		s.Style = document.StyleDashed
	}
	return s
}

func compPoly(fill, stroke color.NRGBA, pts ...f32.Point) *document.Stroke {
	closed := append(append([]f32.Point(nil), pts...), pts[0])
	return &document.Stroke{
		Tool:   document.ToolPen,
		Color:  stroke,
		Fill:   fill,
		Width:  1.6,
		Points: closed,
	}
}

func compCircle(cx, cy, rx, ry float32, fill, stroke color.NRGBA) *document.Stroke {
	return &document.Stroke{
		Tool:   document.ToolPen,
		Color:  stroke,
		Fill:   fill,
		Width:  1.6,
		Points: ink.Build(ink.Circle, f32.Pt(cx-rx, cy-ry), f32.Pt(cx+rx, cy+ry)),
	}
}

func compText(x, y, size float32, col color.NRGBA, body string) *document.RawElement {
	el := &document.RawElement{Name: "text"}
	el.SetAttr("x", document.FormatNum(x))
	el.SetAttr("y", document.FormatNum(y))
	el.SetAttr("size", document.FormatNum(size))
	el.SetAttr("font", "Sans")
	el.SetAttr("color", document.ColorString(col))
	el.SetText(body)
	return el
}

func makeComponent(name, section, tags string, items ...document.Item) *sticker {
	b, _ := (&document.Page{Layers: []*document.Layer{{Items: items}}}).ContentBounds()
	return &sticker{
		name:    name,
		section: section,
		search:  name + " " + section + " " + tags,
		items:   items,
		bounds:  b,
	}
}

func umlComponents() []*sticker {
	return []*sticker{
		makeComponent("Class", "uml", "class diagram box fields methods oop",
			compBox(0, 0, 140, 102, compFill, compStroke, false),
			compLine(0, 28, 140, 28, compStroke, false),
			compLine(0, 64, 140, 64, compStroke, false),
			compText(12, 8, 12, compStroke, "ClassName"),
			compText(12, 34, 10, compStroke, "+ field: Type"),
			compText(12, 70, 10, compStroke, "+ method()"),
		),
		makeComponent("Interface", "uml", "interface abstract stereotype oop",
			compBox(0, 0, 140, 86, compSoft, compAccent, false),
			compLine(0, 38, 140, 38, compAccent, false),
			compText(12, 6, 9.5, compAccent, "«interface»"),
			compText(12, 20, 11.5, compStroke, "Service"),
			compText(12, 46, 10, compStroke, "+ execute()"),
		),
		makeComponent("Actor", "uml", "actor user stick figure use case",
			compCircle(30, 16, 11, 11, compFill, compStroke),
			compLine(30, 27, 30, 60, compStroke, false),
			compLine(10, 40, 50, 40, compStroke, false),
			compLine(30, 60, 14, 86, compStroke, false),
			compLine(30, 60, 46, 86, compStroke, false),
			compText(12, 92, 11, compStroke, "Actor"),
		),
		makeComponent("Use Case", "uml", "use case oval ellipse",
			compCircle(65, 30, 65, 28, compSoft, compAccent),
			compText(28, 22, 12, compStroke, "Use Case"),
		),
		makeComponent("Package", "uml", "package folder module namespace",
			compBox(0, 0, 54, 18, compWarm, compStroke, false),
			compBox(0, 18, 132, 86, compFill, compStroke, false),
			compText(14, 42, 12, compStroke, "Package"),
		),
		makeComponent("Component", "uml", "component module subsystem",
			compBox(12, 0, 140, 72, compFill, compStroke, false),
			compBox(0, 14, 24, 28, compSoft, compStroke, false),
			compBox(0, 42, 24, 56, compSoft, compStroke, false),
			compText(36, 28, 12, compStroke, "Component"),
		),
		makeComponent("Node", "uml", "node deployment server 3d cube",
			compBox(0, 14, 116, 84, compFill, compStroke, false),
			compPoly(compSoft, compStroke, f32.Pt(0, 14), f32.Pt(18, 0), f32.Pt(134, 0), f32.Pt(116, 14)),
			compPoly(compSoft, compStroke, f32.Pt(116, 14), f32.Pt(134, 0), f32.Pt(134, 70), f32.Pt(116, 84)),
			compText(16, 42, 12, compStroke, "Node"),
		),
		makeComponent("Decision", "uml", "decision diamond branch activity",
			compPoly(compWarm, compStroke, f32.Pt(55, 0), f32.Pt(110, 40), f32.Pt(55, 80), f32.Pt(0, 40)),
			compText(34, 33, 11, compStroke, "cond?"),
		),
		makeComponent("Start / End", "uml", "start initial final state activity",
			compCircle(18, 30, 12, 12, compStroke, compStroke),
			compCircle(78, 30, 16, 16, compFill, compStroke),
			compCircle(78, 30, 10, 10, compStroke, compStroke),
		),
		makeComponent("Lifeline", "uml", "sequence diagram lifeline activation",
			compBox(0, 0, 96, 30, compSoft, compAccent, false),
			compText(22, 8, 11.5, compStroke, "Object"),
			compLine(48, 30, 48, 120, compStroke, true),
			compBox(42, 52, 54, 96, compFill, compStroke, false),
		),
		makeComponent("Note", "uml", "note comment annotation",
			compPoly(compWarm, compStroke, f32.Pt(0, 0), f32.Pt(102, 0), f32.Pt(120, 18), f32.Pt(120, 72), f32.Pt(0, 72)),
			compPoly(compFill, compStroke, f32.Pt(102, 0), f32.Pt(120, 18), f32.Pt(102, 18)),
			compText(12, 24, 11.5, compStroke, "Note…"),
		),
		makeComponent("Inheritance", "uml", "inheritance generalization arrow extends",
			compLine(0, 20, 94, 20, compStroke, false),
			compPoly(compFill, compStroke, f32.Pt(94, 10), f32.Pt(114, 20), f32.Pt(94, 30)),
		),
	}
}

func sysDesignComponents() []*sticker {
	return []*sticker{
		makeComponent("Client", "sys", "client browser mobile user device frontend",
			compBox(0, 0, 120, 74, compFill, compStroke, false),
			compLine(0, 18, 120, 18, compStroke, false),
			compText(12, 3, 9.5, compStroke, "● ● ●"),
			compText(36, 38, 12.5, compStroke, "Client"),
		),
		makeComponent("API Gateway", "sys", "api gateway proxy router edge",
			compBox(0, 0, 126, 68, compSoft, compAccent, false),
			compText(18, 26, 12, compStroke, "API Gateway"),
		),
		makeComponent("Load Balancer", "sys", "load balancer lb nginx haproxy alb",
			compPoly(compCyan, compStroke, f32.Pt(56, 0), f32.Pt(112, 36), f32.Pt(56, 72), f32.Pt(0, 36)),
			compText(36, 28, 11.5, compStroke, "LB"),
		),
		makeComponent("CDN", "sys", "cdn cloudflare edge cache static",
			compCircle(50, 36, 48, 34, compCyan, compStroke),
			compText(34, 28, 12.5, compStroke, "CDN"),
		),
		makeComponent("Service", "sys", "microservice server backend api",
			compBox(0, 0, 124, 66, compFill, compStroke, false),
			compText(30, 25, 12.5, compStroke, "Service"),
		),
		makeComponent("Worker / Pod", "sys", "worker container kubernetes pod job",
			compPoly(compGreen, compStroke, f32.Pt(24, 0), f32.Pt(96, 0), f32.Pt(120, 34), f32.Pt(96, 68), f32.Pt(24, 68), f32.Pt(0, 34)),
			compText(34, 26, 12, compStroke, "Worker"),
		),
		makeComponent("Database", "sys", "database db sql postgres mysql cylinder",
			compBox(0, 14, 96, 74, compSoft, compStroke, false),
			compCircle(48, 74, 48, 14, compSoft, compStroke),
			compCircle(48, 14, 48, 14, compFill, compStroke),
			compText(26, 42, 12, compStroke, "DB"),
		),
		makeComponent("Cache", "sys", "cache redis memcached memory",
			compBox(0, 0, 116, 64, compWarm, compStroke, false),
			compText(24, 24, 12, compStroke, "Cache"),
		),
		makeComponent("Object Storage", "sys", "object storage s3 bucket blob",
			compPoly(compCyan, compStroke, f32.Pt(0, 12), f32.Pt(96, 12), f32.Pt(84, 78), f32.Pt(12, 78)),
			compCircle(48, 12, 48, 10, compFill, compStroke),
			compText(22, 40, 11.5, compStroke, "Bucket"),
		),
		makeComponent("Message Queue", "sys", "message queue kafka rabbitmq pubsub event bus",
			compBox(0, 0, 134, 52, compGreen, compStroke, false),
			compLine(34, 0, 34, 52, compStroke, false),
			compLine(68, 0, 68, 52, compStroke, false),
			compLine(102, 0, 102, 52, compStroke, false),
			compText(10, 58, 11, compStroke, "Queue"),
		),
		makeComponent("Auth / Firewall", "sys", "auth firewall waf security shield",
			compPoly(compWarm, compStroke, f32.Pt(0, 12), f32.Pt(46, 0), f32.Pt(92, 12), f32.Pt(84, 60), f32.Pt(46, 84), f32.Pt(8, 60)),
			compText(28, 32, 12, compStroke, "Auth"),
		),
		makeComponent("VPC / Cloud", "sys", "vpc cloud network boundary region cluster",
			compBox(0, 0, 168, 110, color.NRGBA{}, compAccent, true),
			compText(12, 8, 11, compAccent, "VPC / Cloud"),
		),
	}
}
