package main

import (
	"fmt"
	"html"
	"math"
	"strconv"
	"strings"
)

func escXml(s string) string {
	return html.EscapeString(s)
}

type boughTier struct {
	idx      int
	topY     float64
	botY     float64
	topHalfW float64
	botHalfW float64
	droop    float64
	lobes    int
	sway     float64
}

type tierPaths struct {
	d      string
	aoD    string
	ridgeD string
	snowD  string
}

func buildBoughTiers(count int, rng func() float64) []boughTier {
	tiers := make([]boughTier, 0, count)
	span := treeBotY - treeTopY
	for i := 0; i < count; i++ {
		f0 := float64(i) / float64(count)
		f1 := float64(i+1) / float64(count)
		topY := treeTopY
		if i > 0 {
			topY = treeTopY + span*(f0-0.095)
		}
		botY := treeBotY
		if i < count-1 {
			botY = treeTopY + span*(f1+0.025)
		}
		topHalfW := 0.0
		if i > 0 {
			topHalfW = math.Max(10, treeHalfWidthAtY(topY)*0.56)
		}
		botHalfW := treeHalfWidthAtY(botY) * (0.97 + rng()*0.06)
		droop := 10.0 + float64(i)*2.2 + rng()*3.5
		denom := count - 1
		if denom < 1 {
			denom = 1
		}
		lobes := 4 + int(math.Floor((float64(i)/float64(denom))*3.0))
		if lobes > 7 {
			lobes = 7
		}
		sway := (rng()*2 - 1) * 2.4
		tiers = append(tiers, boughTier{
			idx:      i,
			topY:     topY,
			botY:     botY,
			topHalfW: topHalfW,
			botHalfW: botHalfW,
			droop:    droop,
			lobes:    lobes,
			sway:     sway,
		})
	}
	return tiers
}

func buildTierPaths(tier boughTier, rng func() float64, branchSnow int) tierPaths {
	cx := 400.0 + tier.sway
	lx := cx - tier.botHalfW
	rx := cx + tier.botHalfW
	ty := tier.topY
	by := tier.botY
	tlx := cx - tier.topHalfW
	trx := cx + tier.topHalfW

	var rightSide string
	if tier.idx == 0 {
		rightSide = fmt.Sprintf(
			"M %s %s C %s %s %s %s %s %s",
			fmtFix(cx, 1), fmtFix(ty, 1),
			fmtFix(cx+tier.botHalfW*0.36, 1), fmtFix(ty+(by-ty)*0.34, 1),
			fmtFix(rx-tier.botHalfW*0.16, 1), fmtFix(by-16, 1),
			fmtFix(rx, 1), fmtFix(by-2, 1),
		)
	} else {
		rightSide = fmt.Sprintf(
			"M %s %s L %s %s C %s %s %s %s %s %s",
			fmtFix(tlx, 1), fmtFix(ty, 1),
			fmtFix(trx, 1), fmtFix(ty, 1),
			fmtFix(trx+(rx-trx)*0.38, 1), fmtFix(ty+(by-ty)*0.35, 1),
			fmtFix(rx-10, 1), fmtFix(by-14, 1),
			fmtFix(rx, 1), fmtFix(by-2, 1),
		)
	}

	lobeCount := tier.lobes
	segW := (rx - lx) / float64(lobeCount)
	scallops := make([]string, 0, lobeCount)
	for k := lobeCount - 1; k >= 0; k-- {
		xStart := lx + float64(k+1)*segW
		xEnd := lx + float64(k)*segW
		edgeWeight := math.Abs((float64(k)+0.5)/float64(lobeCount)-0.5) * 2
		depth := tier.droop * (0.72 + (1-edgeWeight)*0.48 + (rng()-0.5)*0.16)
		yEnd := by - 2
		if k != 0 {
			yEnd = by + (rng()-0.35)*4
		}
		scallops = append(scallops, fmt.Sprintf(
			"Q %s %s %s %s Q %s %s %s %s",
			fmtFix(xStart-segW*0.25, 1), fmtFix(by+depth, 1),
			fmtFix(xStart-segW*0.5, 1), fmtFix(by+depth*0.86, 1),
			fmtFix(xEnd+segW*0.22, 1), fmtFix(by+depth*0.48, 1),
			fmtFix(xEnd, 1), fmtFix(yEnd, 1),
		))
	}

	var leftSide string
	if tier.idx == 0 {
		leftSide = fmt.Sprintf(
			"C %s %s %s %s %s %s Z",
			fmtFix(lx+tier.botHalfW*0.16, 1), fmtFix(by-16, 1),
			fmtFix(cx-tier.botHalfW*0.36, 1), fmtFix(ty+(by-ty)*0.34, 1),
			fmtFix(cx, 1), fmtFix(ty, 1),
		)
	} else {
		leftSide = fmt.Sprintf(
			"C %s %s %s %s %s %s Z",
			fmtFix(lx+10, 1), fmtFix(by-14, 1),
			fmtFix(tlx-(tlx-lx)*0.38, 1), fmtFix(ty+(by-ty)*0.35, 1),
			fmtFix(tlx, 1), fmtFix(ty, 1),
		)
	}

	d := rightSide + " " + strings.Join(scallops, " ") + " " + leftSide

	aoD := fmt.Sprintf(
		"M %s %s Q %s %s %s %s Q %s %s %s %s Z",
		fmtFix(lx+6, 1), fmtFix(by+2, 1),
		fmtFix(cx, 1), fmtFix(by+tier.droop+11, 1),
		fmtFix(rx-6, 1), fmtFix(by+2, 1),
		fmtFix(cx, 1), fmtFix(by+2, 1),
		fmtFix(lx+6, 1), fmtFix(by+2, 1),
	)

	ridgeCount := lobeCount - 1
	if ridgeCount > 4 {
		ridgeCount = 4
	}
	ridges := make([]string, 0, ridgeCount)
	for r := 1; r <= ridgeCount; r++ {
		frac := float64(r) / float64(ridgeCount+1)
		rx0 := cx + (frac-0.5)*(tier.topHalfW*1.15)
		rx1 := lx + frac*(rx-lx)
		ry0 := ty + (by-ty)*0.24
		ry1 := by - 5 + rng()*6
		ridges = append(ridges, fmt.Sprintf(
			"M %s %s Q %s %s %s %s",
			fmtFix(rx0, 1), fmtFix(ry0, 1),
			fmtFix((rx0+rx1)*0.5+3, 1), fmtFix((ry0+ry1)*0.5, 1),
			fmtFix(rx1, 1), fmtFix(ry1, 1),
		))
	}

	snowAmt := clampFloat(float64(branchSnow)/100.0, 0, 1)
	var snowCaps []string
	if snowAmt > 0.04 {
		thick := 3.2 + snowAmt*6.8
		lw := segW * (0.58 + snowAmt*0.36)
		snowCaps = append(snowCaps, fmt.Sprintf(
			"M %s %s Q %s %s %s %s Q %s %s %s %s Z",
			fmtFix(lx-1.5, 1), fmtFix(by-2.2, 1),
			fmtFix(lx+lw*0.42, 1), fmtFix(by-thick-1.5, 1),
			fmtFix(lx+lw, 1), fmtFix(by+1.2, 1),
			fmtFix(lx+lw*0.5, 1), fmtFix(by+thick*0.72, 1),
			fmtFix(lx-1.5, 1), fmtFix(by-2.2, 1),
		))
		rw := segW * (0.58 + snowAmt*0.36)
		snowCaps = append(snowCaps, fmt.Sprintf(
			"M %s %s Q %s %s %s %s Q %s %s %s %s Z",
			fmtFix(rx+1.5, 1), fmtFix(by-2.2, 1),
			fmtFix(rx-rw*0.42, 1), fmtFix(by-thick-1.5, 1),
			fmtFix(rx-rw, 1), fmtFix(by+1.2, 1),
			fmtFix(rx-rw*0.5, 1), fmtFix(by+thick*0.72, 1),
			fmtFix(rx+1.5, 1), fmtFix(by-2.2, 1),
		))
		for m := 1; m < lobeCount-1; m++ {
			if rng() > 0.25+snowAmt*0.75 {
				continue
			}
			mx := lx + (float64(m)+0.5)*segW
			mw := segW * (0.36 + snowAmt*0.24)
			my := by + tier.droop*0.48 - 1.5
			snowCaps = append(snowCaps, fmt.Sprintf(
				"M %s %s Q %s %s %s %s Q %s %s %s %s Z",
				fmtFix(mx-mw, 1), fmtFix(my, 1),
				fmtFix(mx, 1), fmtFix(my-thick*0.72, 1),
				fmtFix(mx+mw, 1), fmtFix(my+0.5, 1),
				fmtFix(mx, 1), fmtFix(my+thick*0.85, 1),
				fmtFix(mx-mw, 1), fmtFix(my, 1),
			))
		}
	}

	return tierPaths{
		d:      d,
		aoD:    aoD,
		ridgeD: strings.Join(ridges, " "),
		snowD:  strings.Join(snowCaps, " "),
	}
}

func buildSleighSvg(data RepoData, opts RenderOptions, flightMode string, isStatic bool) string {
	deerCount := clampInt(opts.ReindeerCount, 1, 3)
	spd := opts.FlightSpeed
	if spd < 0.5 {
		spd = 1.0
	}
	cruiseDur := fmtFix(18.0/spd, 2)
	bobDur := fmtFix(3.2/spd, 2)
	legDur := fmtFix(0.65/spd, 2)

	trail := `<g opacity="0.88">` +
		`<path d="M -210 14 Q -130 4 -44 10 L -44 15 Q -130 14 -210 20 Z" fill="url(#trailGold)"/>` +
		`<path d="M -165 4 Q -105 -4 -42 2 L -42 5 Q -105 2 -165 9 Z" fill="url(#trailIce)"/>` +
		`<circle cx="-68" cy="6" r="1.6" fill="#fef08a" opacity="0.9"/>` +
		`<circle cx="-96" cy="14" r="1.2" fill="#e0f2fe" opacity="0.82"/>` +
		`<circle cx="-126" cy="8" r="1.5" fill="#fde68a" opacity="0.72"/>` +
		`<circle cx="-152" cy="16" r="1.0" fill="#ffffff" opacity="0.6"/>` +
		`</g>`

	type cargoSlot struct {
		x, y, w, h, rot float64
	}
	cargoSlots := []cargoSlot{
		{x: -30, y: -15, w: 16, h: 15, rot: -6},
		{x: -13, y: -18, w: 17, h: 18, rot: 4},
		{x: 2, y: -14, w: 15, h: 14, rot: 8},
		{x: -24, y: -26, w: 13, h: 11, rot: -10},
		{x: -9, y: -28, w: 12, h: 11, rot: 5},
	}

	dirs := data.TopDirs
	if len(dirs) > 5 {
		dirs = dirs[:5]
	}
	var cargoBuf strings.Builder
	for idx, d := range dirs {
		slot := cargoSlots[idx]
		col := getLangDef(d.Lang).Color
		darkCol := shadeHex(col, -0.32)
		tag := escXml(truncateRunes(d.Name, 7))
		cargoBuf.WriteString(fmt.Sprintf(
			`<g transform="translate(%s,%s) rotate(%s)">`+
				`<rect x="0" y="0" width="%s" height="%s" rx="2" fill="%s" stroke="%s" stroke-width="0.8"/>`+
				`<rect x="%s" y="0" width="2.8" height="%s" fill="#fef3c7" opacity="0.92"/>`+
				`<rect x="0" y="%s" width="%s" height="2.4" fill="#fef3c7" opacity="0.88"/>`+
				`<path d="M %s 0 Q %s -4 %s -0.8 Q %s -4 %s -0.8" fill="none" stroke="#fef3c7" stroke-width="1.1"/>`,
			fmtFix(slot.x, 0), fmtFix(slot.y, 0), fmtFix(slot.rot, 0),
			fmtFix(slot.w, 0), fmtFix(slot.h, 0), col, darkCol,
			fmtFix(slot.w*0.5-1.4, 1), fmtFix(slot.h, 0),
			fmtFix(slot.h*0.44, 1), fmtFix(slot.w, 0),
			fmtFix(slot.w*0.5, 1), fmtFix(slot.w*0.5-4, 1), fmtFix(slot.w*0.5-1.5, 1),
			fmtFix(slot.w*0.5+4, 1), fmtFix(slot.w*0.5+1.5, 1),
		))
		if idx < 3 {
			cargoBuf.WriteString(fmt.Sprintf(
				`<text x="%s" y="-4.5" text-anchor="middle" font-size="5.6" font-family="ui-monospace,SFMono-Regular,Menlo,monospace" fill="#fef9c3" opacity="0.92">%s</text>`,
				fmtFix(slot.w*0.5, 1), tag,
			))
		}
		cargoBuf.WriteString(`</g>`)
	}

	santaSvg := `<g transform="translate(24,-10)">` +
		`<ellipse cx="0" cy="4" rx="8.5" ry="9" fill="#dc2626" stroke="#7f1d1d" stroke-width="0.7"/>` +
		`<rect x="-8.5" y="4" width="17" height="3" rx="1" fill="#1e293b"/>` +
		`<rect x="2.2" y="4" width="3.5" height="3" rx="0.6" fill="#f5c142"/>` +
		`<circle cx="1" cy="-6" r="5.6" fill="#fed7aa"/>` +
		`<path d="M -3.5 -3 Q 1.5 3.5 6.8 -3 Q 4 1 1 1.5 Q -2.2 1 -3.5 -3 Z" fill="#f8fafc"/>` +
		`<circle cx="3.2" cy="-6.8" r="0.8" fill="#0f172a"/>` +
		`<circle cx="5.2" cy="-5.2" r="1.2" fill="#fb7185" opacity="0.7"/>` +
		`<path d="M -5.4 -9 Q -1 -19 -11 -13 L -8 -10 Q -2 -12 6.8 -9.2 Z" fill="#dc2626" stroke="#7f1d1d" stroke-width="0.6"/>` +
		`<ellipse cx="0.6" cy="-9.2" rx="6.6" ry="2.2" fill="#f8fafc"/>` +
		`<circle cx="-11.5" cy="-12.5" r="2.2" fill="#f8fafc"/>` +
		`<path d="M 4 -1 L 12 4" stroke="#dc2626" stroke-width="3.6" stroke-linecap="round"/>` +
		`<circle cx="12.5" cy="4.2" r="2.2" fill="#f8fafc"/>` +
		`</g>`

	sleighBodySvg := `<g>` +
		`<path d="M -38 -6 L 36 -6 L 34 10 L -34 10 Z" fill="#450a0a" opacity="0.9"/>` +
		cargoBuf.String() +
		santaSvg +
		`<path d="M -42 -12 C -32 -14 -26 -2 -10 -2 L 18 -2 C 26 -2 31 -10 39 -10 C 42 -6 41 2 35 10 L -31 10 C -39 8 -45 0 -42 -12 Z" fill="url(#sleighBody)" stroke="#fde68a" stroke-width="1.2"/>` +
		`<path d="M -36 -4 C -24 2 -10 2 18 2 C 26 2 32 -2 38 -5" fill="none" stroke="#f5c142" stroke-width="1.1" opacity="0.88"/>` +
		`<path d="M -28 10 L -28 16 M 18 10 L 18 16" stroke="#b45309" stroke-width="2.1" stroke-linecap="round"/>` +
		`<path d="M -52 14 C -54 18 -46 18 -38 18 L 38 18 C 48 18 53 12 48 6" fill="none" stroke="#f5c142" stroke-width="2.4" stroke-linecap="round"/>` +
		`<path d="M -52 13 C -53 16 -46 16.5 -38 16.5 L 38 16.5 C 47 16.5 51 11 47 6" fill="none" stroke="#fef9c3" stroke-width="0.9" opacity="0.85"/>` +
		`</g>`

	type deerPos struct {
		dx, dy float64
	}
	deerPositions := make([]deerPos, 0, deerCount)
	for i := 0; i < deerCount; i++ {
		deerPositions = append(deerPositions, deerPos{
			dx: float64(88 + i*48),
			dy: float64(-i * 3),
		})
	}

	// 1. 下层拉绳（traceLines）：雪橇前钩 (40, 4) -> 每只驯鹿胸带前环
	var traceBuf strings.Builder
	for i, dp := range deerPositions {
		p0x, p0y := 40.0, 4.0
		if i > 0 {
			p0x = deerPositions[i-1].dx + 10
			p0y = deerPositions[i-1].dy + 3
		}
		p1x := dp.dx + 10
		p1y := dp.dy + 3
		midX := (p0x + p1x) * 0.5
		midY := (p0y+p1y)*0.5 + 4.2
		d := fmt.Sprintf("M %s %s Q %s %s %s %s",
			fmtFix(p0x, 1), fmtFix(p0y, 1),
			fmtFix(midX, 1), fmtFix(midY, 1),
			fmtFix(p1x, 1), fmtFix(p1y, 1),
		)
		traceBuf.WriteString(
			`<path d="` + d + `" fill="none" stroke="#92400e" stroke-width="2.0" stroke-linecap="round"/>` +
				`<path d="` + d + `" fill="none" stroke="#fcd34d" stroke-width="0.9" stroke-linecap="round"/>`,
		)
	}

	// 2. 上层主缰绳（reinLines）：圣诞老人手部 (36.5, -5.8) -> 逐鹿串联至领头鹿笼头
	var reinBuf strings.Builder
	rx0, ry0 := 36.5, -5.8
	for i, dp := range deerPositions {
		rx1 := dp.dx + 22.5
		ry1 := dp.dy - 7.5
		cx := (rx0 + rx1) * 0.5
		sag := 4.5
		if i == 0 {
			sag = 7.5
		}
		cy := math.Max(ry0, ry1) + sag
		d := fmt.Sprintf("M %s %s Q %s %s %s %s",
			fmtFix(rx0, 1), fmtFix(ry0, 1),
			fmtFix(cx, 1), fmtFix(cy, 1),
			fmtFix(rx1, 1), fmtFix(ry1, 1),
		)
		reinBuf.WriteString(
			`<path d="` + d + `" fill="none" stroke="#78350f" stroke-width="1.9" stroke-linecap="round"/>` +
				`<path d="` + d + `" fill="none" stroke="#fde68a" stroke-width="1.0" stroke-linecap="round"/>`,
		)
		rx0 = dp.dx + 12
		ry0 = dp.dy - 3.5
	}

	// 3. 驯鹿躯干、奔跑动画腿部与金色马具
	var deerBuf strings.Builder
	for i, dp := range deerPositions {
		isLead := i == deerCount-1
		coat := "#8b5732"
		if i%2 == 0 {
			coat = "#9a653d"
		}
		belly := "#d6b08a"
		legDelay := fmtFix(-(float64(i) * 0.19), 2)

		backCls := ""
		frontCls := ""
		backStyle := ""
		frontStyle := ""
		if !isStatic {
			backCls = "deer-leg-back"
			frontCls = "deer-leg-front"
			st := fmt.Sprintf(` style="animation-duration:%ss;animation-delay:%ss"`, legDur, legDelay)
			backStyle = st
			frontStyle = st
		}

		nose := `<circle cx="27.5" cy="-8.2" r="1.5" fill="#1e293b"/>`
		if isLead {
			glowCls := ""
			if !isStatic {
				glowCls = ` class="rudolph-glow"`
			}
			nose = `<circle cx="27.8" cy="-8.2" r="6.8" fill="#ef4444"` + glowCls + `/>` +
				`<circle cx="27.8" cy="-8.2" r="2.2" fill="#ef4444"/>` +
				`<circle cx="27.2" cy="-8.8" r="0.7" fill="#fee2e2"/>`
		}

		deerBuf.WriteString(fmt.Sprintf(
			`<g transform="translate(%s,%s)">`+
				`<g class="%s"%s>`+
				`<path d="M -8 5 L -13 13 L -18 16" fill="none" stroke="#6b3f20" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"/>`+
				`<path d="M -4 5 L -7 14 L -11 19" fill="none" stroke="%s" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round"/>`+
				`</g>`+
				`<g class="%s"%s>`+
				`<path d="M 10 5 L 17 12 L 22 14" fill="none" stroke="#6b3f20" stroke-width="2.3" stroke-linecap="round" stroke-linejoin="round"/>`+
				`<path d="M 13 5 L 19 11 L 25 10" fill="none" stroke="%s" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"/>`+
				`</g>`+
				`<ellipse cx="-16" cy="-1" rx="3.2" ry="1.8" fill="#fef3c7" transform="rotate(-24,-16,-1)"/>`+
				`<ellipse cx="0" cy="2" rx="15.5" ry="6.8" fill="%s" stroke="#5b3419" stroke-width="0.7"/>`+
				`<ellipse cx="1" cy="5.2" rx="11.5" ry="2.8" fill="%s" opacity="0.75"/>`+
				`<path d="M 9 -1 L 16 -10 L 21 -8 L 13 3 Z" fill="%s"/>`+
				`<path d="M -1 -4.6 L -1 8.8" fill="none" stroke="#78350f" stroke-width="2.3"/>`+
				`<path d="M -1 -4.6 L -1 8.8" fill="none" stroke="#f5c142" stroke-width="1.0"/>`+
				`<path d="M 7 -3.8 Q 11 1.5 13 6.2" fill="none" stroke="#78350f" stroke-width="2.4" stroke-linecap="round"/>`+
				`<path d="M 7 -3.8 Q 11 1.5 13 6.2" fill="none" stroke="#f5c142" stroke-width="1.1" stroke-linecap="round"/>`+
				`<path d="M 10 -4.8 Q 14.5 -3.6 17.6 -1.5" fill="none" stroke="#dc2626" stroke-width="2.3" stroke-linecap="round"/>`+
				`<circle cx="15.4" cy="-1.2" r="1.7" fill="#fde047" stroke="#b45309" stroke-width="0.5"/>`+
				`<ellipse cx="21" cy="-9" rx="6.8" ry="3.8" fill="%s" transform="rotate(8,21,-9)"/>`+
				`<ellipse cx="16.2" cy="-12.5" rx="3.4" ry="1.3" fill="#6b3f20" transform="rotate(-38,16.2,-12.5)"/>`+
				`<path d="M 18.5 -12 L 17.5 -20 M 17.8 -16 L 14.5 -18.5 M 18 -15.5 L 21.5 -18.2 M 20 -12 L 22 -19.5 M 21 -16 L 24.5 -17.8" fill="none" stroke="#5b3419" stroke-width="1.2" stroke-linecap="round"/>`+
				`<path d="M 21.8 -11.5 L 24.5 -6.2" fill="none" stroke="#f5c142" stroke-width="1.15" stroke-linecap="round"/>`+
				`<circle cx="22.8" cy="-7.6" r="1.1" fill="#fde047"/>`+
				`<circle cx="20.6" cy="-9.9" r="0.9" fill="#0f172a"/>`+
				`%s</g>`,
			fmtFix(dp.dx, 0), fmtFix(dp.dy, 0),
			backCls, backStyle, coat,
			frontCls, frontStyle, coat,
			coat, belly, coat, coat,
			nose,
		))
	}

	inner := trail + traceBuf.String() + sleighBodySvg + deerBuf.String() + reinBuf.String()
	switch flightMode {
	case "cruise":
		return fmt.Sprintf(
			`<g class="sleigh-cruise" style="animation-duration:%ss"><g class="sleigh-bob" style="animation-duration:%ss">%s</g></g>`,
			cruiseDur, bobDur, inner,
		)
	case "hover":
		return fmt.Sprintf(
			`<g transform="translate(360,66) scale(0.82)"><g class="sleigh-bob" style="animation-duration:%ss">%s</g></g>`,
			bobDur, inner,
		)
	default:
		return `<g transform="translate(360,66) scale(0.82)">` + inner + `</g>`
	}
}

func slidingEmperorInner(wingCls, feetCls, sprayCls string, isStatic bool) string {
	sc := ""
	if !isStatic {
		sc = sprayCls
	}
	return `<g>` +
		`<g opacity="0.24" transform="scale(1,-0.34) translate(0,-2)">` +
		`<ellipse cx="-2" cy="-9" rx="28" ry="10" fill="url(#penguinReflectGrad)"/>` +
		`<ellipse cx="26" cy="-12" rx="10" ry="6.2" fill="url(#penguinReflectGrad)"/>` +
		`</g>` +
		`<ellipse cx="-1" cy="1.2" rx="34" ry="3.8" fill="url(#pgContactGrad)"/>` +
		`<g class="` + sc + `">` +
		`<ellipse cx="-28" cy="-1.5" rx="9" ry="3.8" fill="url(#pgSnowPuff)"/>` +
		`<circle cx="-36" cy="-5.2" r="2.2" fill="#ffffff" opacity="0.88"/>` +
		`<circle cx="-41" cy="-2.8" r="1.4" fill="#e0f2fe" opacity="0.8"/>` +
		`<circle cx="-33" cy="-8.5" r="1.2" fill="#ffffff" opacity="0.72"/>` +
		`<ellipse cx="20" cy="-0.8" rx="6.5" ry="2.2" fill="url(#pgSnowPuff)"/>` +
		`</g>` +
		`<g class="` + feetCls + `">` +
		`<path d="M -22 -6 L -34 -3 L -38 -1 L -30 0.5 L -22 -2.5 Z" fill="#1e293b" stroke="#0b111c" stroke-width="0.6"/>` +
		`<path d="M -24 -4.5 L -33 -0.5 L -37 1.2 L -29 2 L -22 -1 Z" fill="#334155" stroke="#0f172a" stroke-width="0.5"/>` +
		`</g>` +
		`<path d="M -26 -3.5 C -23 -16 -6 -20 14 -16 C 22 -14 27 -9 27 -3.5 C 24 0.5 -20 1.2 -26 -3.5 Z" fill="url(#empBackGrad)" stroke="#070c14" stroke-width="0.7"/>` +
		`<path d="M -22 -2.6 C -16 -10.5 6 -11.5 23 -7.5 C 26 -5.5 26 -2.4 22 -0.6 C 9 1.0 -14 0.9 -22 -2.6 Z" fill="url(#empBellyGrad)"/>` +
		`<path d="M -18 -13 C -4 -17.5 11 -16.5 22 -12" fill="none" stroke="#93c5fd" stroke-width="1.0" stroke-linecap="round" opacity="0.52"/>` +
		`<path d="M 19 -14.5 C 24 -19 32 -18.5 34.5 -12.5 C 35.5 -8.5 32 -5.5 25 -6 C 21 -7 18 -11 19 -14.5 Z" fill="#0d1522" stroke="#05080f" stroke-width="0.6"/>` +
		`<path d="M 21.5 -12 C 25.5 -13.5 29 -11.5 27.5 -7.8 C 25.2 -6.5 22 -7.8 21.5 -12 Z" fill="url(#empEarPatch)"/>` +
		`<path d="M 33.8 -12.8 L 43.2 -10.6 L 34.2 -8.8 Z" fill="#1e293b"/>` +
		`<path d="M 34.2 -10.4 L 41.8 -10.2 L 34.4 -9.0 Z" fill="#f97316"/>` +
		`<circle cx="29.4" cy="-12.6" r="1.35" fill="#020617"/>` +
		`<circle cx="29.8" cy="-13.0" r="0.45" fill="#ffffff"/>` +
		`<g class="` + wingCls + `">` +
		`<path d="M 9 -10 C -1 -12 -14 -8 -21 -2.5 C -12 -2 -1 -4.5 9 -7.2 Z" fill="url(#empFlipperGrad)" stroke="#060b14" stroke-width="0.6"/>` +
		`<path d="M 6 -9 C -2 -10.2 -11 -7.2 -17 -3.4" fill="none" stroke="#64748b" stroke-width="0.7" opacity="0.55"/>` +
		`</g>` +
		`</g>`
}

type penguinPack struct {
	css          string
	iceTracksSvg string
	penguinsSvg  string
}

func buildPenguinsSvg(opts RenderOptions, isStatic bool) penguinPack {
	if !opts.ShowPenguins {
		return penguinPack{}
	}
	spd := opts.AnimalSpeed
	if spd < 0.5 {
		spd = 1.0
	}
	durVal := 13.0 / spd
	dur := fmtFix(durVal, 2)
	delay1 := fmtFix(-durVal*0.62, 2)
	delay2 := fmtFix(-durVal*0.25, 2)

	minOp, maxOp := 0.40, 0.86
	switch opts.PrintLife {
	case "fast":
		minOp, maxOp = 0.16, 0.76
	case "long":
		minOp, maxOp = 0.72, 0.96
	}
	grooveOp := math.Max(0.42, maxOp*0.86)
	if isStatic {
		grooveOp = maxOp
	}

	var tracks strings.Builder
	if opts.ShowFootprints {
		cls := "pg-ice-groove"
		st2 := fmt.Sprintf("opacity:%s;animation-delay:%ss", fmtFix(grooveOp, 2), delay2)
		if isStatic {
			cls = ""
			st2 = fmt.Sprintf("opacity:%s", fmtFix(grooveOp, 2))
		}
		tracks.WriteString(fmt.Sprintf(
			`<g class="%s" style="opacity:%s">`+
				`<path d="M 0 520 Q 220 518 440 520 Q 640 522 800 519" fill="none" stroke-width="4.6" class="fp-groove"/>`+
				`<path d="M 0 522 Q 220 520 440 522 Q 640 524 800 521" fill="none" stroke-width="0.9" class="fp-rim"/>`+
				`</g>`+
				`<g class="%s" style="%s">`+
				`<path d="M 0 530 Q 240 532 480 529 Q 660 527 800 530" fill="none" stroke-width="5.8" class="fp-groove"/>`+
				`<path d="M 0 532.5 Q 240 534.5 480 531.5 Q 660 529.5 800 532.5" fill="none" stroke-width="1.0" class="fp-rim"/>`+
				`</g>`,
			cls, fmtFix(grooveOp, 2),
			cls, st2,
		))
	}

	wingCls := ""
	feetCls := ""
	p2Cls := ""
	p2Style := ""
	p2Transform := `transform="translate(226,520) scale(0.78)"`
	p1Cls := ""
	p1Transform := `transform="translate(546,530) scale(0.88)"`
	if !isStatic {
		wingCls = "pg-slide-wing"
		feetCls = "pg-slide-feet"
		p2Cls = "pg-slide-b"
		p2Style = fmt.Sprintf(` style="animation-delay:%ss"`, delay2)
		p2Transform = `transform=""`
		p1Cls = "pg-slide-a"
		p1Transform = `transform=""`
	}

	p2 := `<g class="` + p2Cls + `"` + p2Style + ` ` + p2Transform + `>` +
		slidingEmperorInner(wingCls, feetCls, "pg-slide-spray", isStatic) + `</g>`
	p1 := `<g class="` + p1Cls + `" ` + p1Transform + `>` +
		slidingEmperorInner(wingCls, feetCls, "pg-slide-spray", isStatic) + `</g>`

	css := ""
	if !isStatic {
		css = fmt.Sprintf(`
      @keyframes pg-glide-a {
        0%% { transform: translate(-92px,530px) scale(0.88); }
        100%% { transform: translate(892px,530px) scale(0.88); }
      }
      @keyframes pg-glide-b {
        0%% { transform: translate(-88px,520px) scale(0.78); }
        100%% { transform: translate(888px,520px) scale(0.78); }
      }
      @keyframes pg-slide-wing-row { 0%%,100%% { transform: rotate(4deg); } 50%% { transform: rotate(-14deg); } }
      @keyframes pg-slide-kick-anim { 0%%,100%% { transform: rotate(-8deg); } 50%% { transform: rotate(10deg); } }
      @keyframes pg-slide-spray-anim { 0%%,100%% { opacity: 0.46; transform: translate(0,0) scale(0.92); } 50%% { opacity: 0.94; transform: translate(-4px,-1.5px) scale(1.12); } }
      @keyframes pg-ice-groove-pulse { 0%%,100%% { opacity: %s; } 50%% { opacity: %s; } }
      .pg-slide-a { animation: pg-glide-a %ss linear %ss infinite; }
      .pg-slide-b { animation: pg-glide-b %ss linear infinite; }
      .pg-slide-wing { transform-origin: 8px -9px; animation: pg-slide-wing-row %ss ease-in-out infinite; }
      .pg-slide-feet { transform-origin: -22px -4px; animation: pg-slide-kick-anim %ss ease-in-out infinite; }
      .pg-slide-spray { animation: pg-slide-spray-anim %ss ease-in-out infinite; }
      .pg-ice-groove { animation: pg-ice-groove-pulse %ss ease-in-out infinite; }
    `,
			fmtFix(minOp, 2), fmtFix(maxOp, 2),
			dur, delay1,
			dur,
			fmtFix(1.15/spd, 2),
			fmtFix(0.72/spd, 2),
			fmtFix(0.85/spd, 2),
			dur,
		)
	}

	return penguinPack{
		css:          css,
		iceTracksSvg: tracks.String(),
		penguinsSvg:  p2 + p1,
	}
}

func generateSVG(data RepoData, opts RenderOptions) (string, RenderMeta) {
	isStatic := opts.NoAnim
	flightMode := opts.FlightMode
	if flightMode == "" {
		flightMode = "cruise"
	}
	effectiveFlightMode := flightMode
	if flightMode != "hidden" && isStatic {
		effectiveFlightMode = "static"
	}

	title := opts.Title
	if title == "" {
		title = data.Title
	}
	if title == "" {
		title = "repo-tree"
	}

	branchSnow := data.BranchSnow
	if opts.BranchSnow >= 0 {
		branchSnow = clampInt(opts.BranchSnow, 0, 100)
	}
	if branchSnow < 0 {
		branchSnow = 36
	}

	stars := opts.Stars
	if stars < 0 {
		stars = 0
	}

	rng := mulberry32(fnv1a32(title))
	tierCount := calcTiers(data.Files)
	skyStarCount := calcSkyStarCount(stars, opts.MinSkyStars, opts.MaxSkyStars)
	flakeCount := calcSnowflakeCount(data.Commits, opts.SnowMode)
	langs := getNormalizedLangs(data.Langs)

	// 1. 星空
	starColors := []string{"#f8fafc", "#fef9c3", "#e0f2fe", "#ffffff"}
	var skyStarsBuf strings.Builder
	for i := 0; i < skyStarCount; i++ {
		sx := 16.0 + rng()*768.0
		sy := 14.0 + rng()*432.0
		if math.Hypot(sx-668, sy-96) < 56 {
			sx = math.Mod(sx+260, 740) + 20
		}
		sr := 0.75 + rng()*1.45
		op := fmtFix(0.38+rng()*0.6, 2)
		fill := starColors[int(math.Floor(rng()*float64(len(starColors))))]
		dl := fmtFix(rng()*4.5, 2)
		dur := fmtFix(2.8+rng()*3.0, 2)
		twCls := "sky-star"
		twStyle := ""
		if !isStatic {
			twCls = "sky-star twinkle"
			twStyle = fmt.Sprintf(` style="animation-duration:%ss;animation-delay:%ss"`, dur, dl)
		}
		if i%9 == 0 {
			s := fmtFix(sr*2.1, 1)
			r48 := fmtFix(sr*0.48, 1)
			skyStarsBuf.WriteString(fmt.Sprintf(
				`<g class="%s"%s transform="translate(%s,%s)">`+
					`<path d="M 0 -%s L %s -%s L %s 0 L %s %s L 0 %s L -%s %s L -%s 0 L -%s -%s Z" fill="%s" opacity="%s"/>`+
					`</g>`,
				twCls, twStyle, fmtFix(sx, 1), fmtFix(sy, 1),
				s, r48, r48, s, r48, r48, s, r48, r48, s, r48, r48,
				fill, op,
			))
		} else {
			skyStarsBuf.WriteString(fmt.Sprintf(
				`<circle class="%s"%s cx="%s" cy="%s" r="%s" fill="%s" opacity="%s"/>`,
				twCls, twStyle, fmtFix(sx, 1), fmtFix(sy, 1), fmtFix(sr, 2), fill, op,
			))
		}
	}

	// 2. 分层松树几何（自底向上渲染，确保上层阴影自然压在下层之上）
	boughTiers := buildBoughTiers(tierCount, rng)
	var tierSvgsBuf strings.Builder
	for i := len(boughTiers) - 1; i >= 0; i-- {
		t := boughTiers[i]
		paths := buildTierPaths(t, rng, branchSnow)
		gradId := "pineGrad1"
		if i%2 == 0 {
			gradId = "pineGrad0"
		}
		if i < len(boughTiers)-1 {
			tierSvgsBuf.WriteString(`<path d="` + paths.aoD + `" fill="#041812" opacity="0.34"/>`)
		}
		tierSvgsBuf.WriteString(`<path d="` + paths.d + `" fill="url(#` + gradId + `)" stroke="#062319" stroke-width="0.9"/>`)
		if paths.ridgeD != "" {
			tierSvgsBuf.WriteString(`<path d="` + paths.ridgeD + `" fill="none" stroke="#4ade80" stroke-width="0.9" stroke-linecap="round" opacity="0.14"/>`)
		}
		if paths.snowD != "" {
			tierSvgsBuf.WriteString(`<path d="` + paths.snowD + `" class="snow-trim"/>`)
		}
	}

	// 3. 纯装饰性彩灯带（独立于 Commit）
	palettes := map[string][]string{
		"warm":      {"#fef08a", "#f5c142", "#fde68a", "#fef9c3"},
		"vintage":   {"#ef4444", "#34d399", "#38bdf8", "#fbbf24", "#c084fc"},
		"champagne": {"#f8fafc", "#e0f2fe", "#fef9c3", "#f1f5f9"},
	}
	var garlandWiresBuf, garlandBulbsBuf strings.Builder
	if opts.GarlandStyle != "off" {
		if pal, ok := palettes[opts.GarlandStyle]; ok {
			wireCount := clampInt(tierCount-1, 3, 6)
			bulbIdx := 0
			for w := 0; w < wireCount; w++ {
				denom := wireCount - 1
				if denom < 1 {
					denom = 1
				}
				yBase := treeTopY + 42 + (float64(w)/float64(denom))*(treeBotY-treeTopY-76)
				half := treeHalfWidthAtY(yBase) * 0.86
				p0x := 400 - half
				p0y := yBase - 6
				p2x := 400 + half
				p2y := yBase + 4
				cx := 400.0
				cy := yBase + 16 + float64(w*2)
				garlandWiresBuf.WriteString(fmt.Sprintf(
					`<path d="M %s %s Q %s %s %s %s" fill="none" stroke="#1e293b" stroke-width="1.35" opacity="0.82"/>`,
					fmtFix(p0x, 1), fmtFix(p0y, 1), fmtFix(cx, 1), fmtFix(cy, 1), fmtFix(p2x, 1), fmtFix(p2y, 1),
				))
				count := 6 + w*2
				for b := 0; b < count; b++ {
					bDenom := count - 1
					if bDenom < 1 {
						bDenom = 1
					}
					u := 0.08 + (float64(b)/float64(bDenom))*0.84
					mu := 1 - u
					bx := mu*mu*p0x + 2*mu*u*cx + u*u*p2x
					by := mu*mu*p0y + 2*mu*u*cy + u*u*p2y
					col := pal[bulbIdx%len(pal)]
					bCls := ""
					bStyle := ""
					if !isStatic {
						bCls = "garland-bulb"
						bStyle = fmt.Sprintf(` style="animation-delay:%ss"`, fmtFix(-(float64(bulbIdx)*0.14), 2))
					}
					garlandBulbsBuf.WriteString(fmt.Sprintf(
						`<g class="%s"%s transform="translate(%s,%s)">`+
							`<circle r="6.2" fill="%s" opacity="0.24"/>`+
							`<circle r="2.7" fill="%s" stroke="#0f172a" stroke-width="0.45"/>`+
							`<circle cx="-0.7" cy="-0.8" r="0.8" fill="#ffffff" opacity="0.9"/>`+
							`</g>`,
						bCls, bStyle, fmtFix(bx, 1), fmtFix(by, 1), col, col,
					))
					bulbIdx++
				}
			}
		}
	}

	// 4. 语言彩球（按语言占比分配并严格内嵌在松枝轮廓内）
	nFiles := data.Files
	if nFiles < 4 {
		nFiles = 4
	}
	ornamentCount := clampInt(int(math.Round(8.0+math.Log2(float64(nFiles))*2.4)), 12, 34)
	ornamentLangs := make([]NormalizedLang, 0, ornamentCount)
	for i := 0; i < ornamentCount; i++ {
		target := ((float64(i) + 0.5) / float64(ornamentCount)) * 100.0
		acc := 0.0
		picked := langs[0]
		for _, l := range langs {
			acc += l.Pct
			if target <= acc {
				picked = l
				break
			}
		}
		ornamentLangs = append(ornamentLangs, picked)
	}

	type placedOrn struct {
		x, y, r float64
	}
	placedOrns := make([]placedOrn, 0, ornamentCount)
	var ornamentsBuf strings.Builder
	for i := 0; i < ornamentCount; i++ {
		lang := ornamentLangs[i]
		r := 4.6 + rng()*2.4
		bestX := 400.0
		bestY := treeTopY + 42
		bestScore := -1.0
		for attempt := 0; attempt < 10; attempt++ {
			oy := treeTopY + 34 + math.Pow((float64(i)+0.5)/float64(ornamentCount), 0.78)*(treeBotY-treeTopY-58) + (rng()-0.5)*18
			clampedY := clampFloat(oy, treeTopY+30, treeBotY-18)
			half := math.Max(8, treeHalfWidthAtY(clampedY)*0.76)
			ox := 400 + (rng()*2-1)*half
			minDist := math.Inf(1)
			for _, p := range placedOrns {
				d := math.Hypot(ox-p.x, clampedY-p.y) - (r + p.r)
				if d < minDist {
					minDist = d
				}
			}
			if minDist >= 6 {
				bestX = ox
				bestY = clampedY
				break
			}
			if minDist > bestScore {
				bestScore = minDist
				bestX = ox
				bestY = clampedY
			}
		}
		placedOrns = append(placedOrns, placedOrn{x: bestX, y: bestY, r: r})
		darkCol := shadeHex(lang.Color, -0.34)
		lightCol := shadeHex(lang.Color, 0.28)
		ornamentsBuf.WriteString(fmt.Sprintf(
			`<g transform="translate(%s,%s)">`+
				`<line x1="0" y1="%s" x2="0" y2="%s" stroke="#cbd5e1" stroke-width="0.7" opacity="0.7"/>`+
				`<rect x="-1.5" y="%s" width="3" height="2" rx="0.6" fill="#cbd5e1"/>`+
				`<circle r="%s" fill="%s" stroke="%s" stroke-width="0.85"/>`+
				`<circle cx="%s" cy="%s" r="%s" fill="%s" opacity="0.32"/>`+
				`<path d="M %s %s A %s %s 0 0 1 %s %s" fill="none" stroke="#ffffff" stroke-width="1.1" stroke-linecap="round" opacity="0.82"/>`+
				`</g>`,
			fmtFix(bestX, 1), fmtFix(bestY, 1),
			fmtFix(-r-3.6, 1), fmtFix(-r+0.2, 1),
			fmtFix(-r-1.2, 1),
			fmtFix(r, 1), lang.Color, darkCol,
			fmtFix(-r*0.22, 1), fmtFix(-r*0.22, 1), fmtFix(r*0.62, 1), lightCol,
			fmtFix(-r*0.45, 1), fmtFix(-r*0.15, 1), fmtFix(r*0.55, 1), fmtFix(r*0.55, 1), fmtFix(-r*0.05, 1), fmtFix(-r*0.55, 1),
		))
	}

	// 5. TODO（琥珀小菱形吊签）与 FIXME（红灯球警戒）
	todoDraw := data.TODO
	if todoDraw > 16 {
		todoDraw = 16
	}
	var todoBuf strings.Builder
	for i := 0; i < todoDraw; i++ {
		ty := treeTopY + 46 + rng()*(treeBotY-treeTopY-82)
		half := treeHalfWidthAtY(ty) * 0.70
		tx := 400 + (rng()*2-1)*half
		todoBuf.WriteString(fmt.Sprintf(
			`<g transform="translate(%s,%s)">`+
				`<line x1="0" y1="-6" x2="0" y2="-2.8" stroke="#fef3c7" stroke-width="0.7" opacity="0.75"/>`+
				`<polygon points="0,-3.2 3.8,1.6 0,6.4 -3.8,1.6" fill="#f59e0b" stroke="#78350f" stroke-width="0.65"/>`+
				`<circle cx="-1" cy="0.3" r="0.8" fill="#fef3c7" opacity="0.85"/>`+
				`</g>`,
			fmtFix(tx, 1), fmtFix(ty, 1),
		))
	}

	fixmeDraw := data.FIXME
	if fixmeDraw > 14 {
		fixmeDraw = 14
	}
	var fixmeBuf strings.Builder
	for i := 0; i < fixmeDraw; i++ {
		fy := treeTopY + 72 + rng()*(treeBotY-treeTopY-98)
		half := treeHalfWidthAtY(fy) * 0.72
		fx := 400 + (rng()*2-1)*half
		dl := fmtFix(rng()*0.9, 2)
		fCls := ""
		fStyle := ""
		if !isStatic {
			fCls = "fixme-beacon"
			fStyle = fmt.Sprintf(` style="animation-delay:%ss"`, dl)
		}
		fixmeBuf.WriteString(fmt.Sprintf(
			`<g class="%s"%s transform="translate(%s,%s)">`+
				`<circle r="7.5" fill="#ef4444" opacity="0.28"/>`+
				`<circle r="3.6" fill="#ef4444" stroke="#7f1d1d" stroke-width="0.7"/>`+
				`<circle cx="-1.1" cy="-1.1" r="1.0" fill="#fee2e2" opacity="0.9"/>`+
				`</g>`,
			fCls, fStyle, fmtFix(fx, 1), fmtFix(fy, 1),
		))
	}

	// 5b. 树根处 FIXME 黑煤块（稳放于上方雪丘，不进入冰面）
	coalCount := 0
	if data.FIXME > 0 {
		coalCount = int(math.Ceil(float64(data.FIXME) / 2.0))
		if coalCount < 1 {
			coalCount = 1
		}
		if coalCount > 6 {
			coalCount = 6
		}
	}
	coalSpots := [][2]int{
		{374, 488}, {426, 489}, {363, 490},
		{438, 490}, {382, 491}, {418, 491},
	}
	var coalBuf strings.Builder
	for i := 0; i < coalCount; i++ {
		sp := coalSpots[i]
		sc := fmtFix(0.85+rng()*0.3, 2)
		coalBuf.WriteString(fmt.Sprintf(
			`<g transform="translate(%d,%d) scale(%s)">`+
				`<ellipse cx="0" cy="2.6" rx="6.2" ry="1.8" class="trunk-shadow"/>`+
				`<path d="M -5.4 1.6 L -4.2 -3.4 L 0.6 -4.6 L 5.0 -2.2 L 5.6 1.8 L 0.8 2.8 Z" fill="#1e293b" stroke="#020617" stroke-width="0.6"/>`+
				`<path d="M -3.4 -3.1 L 0.4 -4.3 L 3.4 -2.6 L 0.2 -1.8 Z" fill="#e2e8f0" opacity="0.58"/>`+
				`</g>`,
			sp[0], sp[1], sc,
		))
	}

	// 6. 鹿车隐藏时，把 TopDirs 目录礼盒放回树根两侧雪丘上
	var groundGiftsBuf strings.Builder
	if effectiveFlightMode == "hidden" {
		dirs := data.TopDirs
		if len(dirs) > 5 {
			dirs = dirs[:5]
		}
		giftSpots := []float64{338, 456, 306, 488, 368}
		for idx, d := range dirs {
			col := getLangDef(d.Lang).Color
			w := float64(22 + (idx%2)*4)
			h := float64(16 + ((idx * 3) % 7))
			gx := giftSpots[idx] - w*0.5
			gy := 493 - h
			lbl := escXml(truncateRunes(d.Name, 7))
			groundGiftsBuf.WriteString(fmt.Sprintf(
				`<g>`+
					`<ellipse cx="%s" cy="493.5" rx="%s" ry="2.2" class="trunk-shadow"/>`+
					`<rect x="%s" y="%s" width="%s" height="%s" rx="2.4" fill="%s" stroke="%s" stroke-width="0.8"/>`+
					`<rect x="%s" y="%s" width="3.6" height="%s" fill="#fef3c7" opacity="0.92"/>`+
					`<rect x="%s" y="%s" width="%s" height="3" fill="#fef3c7" opacity="0.88"/>`+
					`<path d="M %s %s Q %s %s %s %s Q %s %s %s %s" fill="none" stroke="#fef3c7" stroke-width="1.3"/>`+
					`<text x="%s" y="%s" text-anchor="middle" font-size="7" font-family="ui-monospace,SFMono-Regular,Menlo,monospace" class="footer-text" opacity="0.9">%s</text>`+
					`</g>`,
				fmtFix(gx+w*0.5, 1), fmtFix(w*0.56, 1),
				fmtFix(gx, 1), fmtFix(gy, 1), fmtFix(w, 0), fmtFix(h, 0), col, shadeHex(col, -0.34),
				fmtFix(gx+w*0.5-1.8, 1), fmtFix(gy, 1), fmtFix(h, 0),
				fmtFix(gx, 1), fmtFix(gy+h*0.5-1.5, 1), fmtFix(w, 0),
				fmtFix(gx+w*0.5, 1), fmtFix(gy, 1),
				fmtFix(gx+w*0.5-6, 1), fmtFix(gy-5.5, 1), fmtFix(gx+w*0.5-2, 1), fmtFix(gy-1, 1),
				fmtFix(gx+w*0.5+6, 1), fmtFix(gy-5.5, 1), fmtFix(gx+w*0.5+2, 1), fmtFix(gy-1, 1),
				fmtFix(gx+w*0.5, 1), fmtFix(gy-5, 1), lbl,
			))
		}
	}

	// 7. 精致树顶五角星与「求 Star」漂浮气泡
	starPts := make([]string, 0, 10)
	for k := 0; k < 10; k++ {
		ang := (-math.Pi / 2) + (float64(k)*math.Pi)/5.0
		rad := 5.4
		if k%2 == 0 {
			rad = 13.0
		}
		starPts = append(starPts, fmtFix(math.Cos(ang)*rad, 1)+","+fmtFix(math.Sin(ang)*rad, 1))
	}
	calloutRaw := strings.TrimSpace(opts.StarCalloutText)
	starCalloutSvg := ""
	if opts.ShowStarCallout && calloutRaw != "" {
		clipped := truncateUnits(calloutRaw, 18)
		bw := math.Max(58, math.Round(displayUnits(clipped)*6.9+18))
		cCls := "star-callout"
		if isStatic {
			cCls = ""
		}
		starCalloutSvg = fmt.Sprintf(
			`<g class="%s" transform="translate(420,114)">`+
				`<polygon points="5,7 -2,14 14,9" class="callout-bg" stroke-width="0.9"/>`+
				`<rect x="0" y="-12" width="%s" height="22" rx="11" class="callout-bg" stroke-width="1"/>`+
				`<text x="%s" y="3" text-anchor="middle" font-size="10.5" font-weight="600" font-family="ui-monospace,SFMono-Regular,Menlo,monospace" class="callout-text">%s</text>`+
				`</g>`,
			cCls, fmtFix(bw, 0), fmtFix(bw/2, 1), escXml(clipped),
		)
	}

	// 8. 三层景深飘雪
	windDx := int(math.Round(opts.Wind * 140))
	var farF, midF, nearF strings.Builder
	for i := 0; i < flakeCount; i++ {
		fx := rng()*860 - 30
		fy0 := rng() * 525
		bucket := i % 10
		if bucket < 5 {
			r := fmtFix(0.9+rng()*0.9, 1)
			op := fmtFix(0.28+rng()*0.28, 2)
			dur := fmtFix(11.5+rng()*5, 2)
			delay := fmtFix(-rng()*14, 2)
			if isStatic {
				farF.WriteString(fmt.Sprintf(`<circle cx="%s" cy="%s" r="%s" fill="#e2e8f0" opacity="%s"/>`, fmtFix(fx, 1), fmtFix(fy0, 1), r, op))
			} else {
				farF.WriteString(fmt.Sprintf(`<g class="flake-far" style="animation-duration:%ss;animation-delay:%ss"><circle cx="%s" cy="0" r="%s" fill="#e2e8f0" opacity="%s"/></g>`, dur, delay, fmtFix(fx, 1), r, op))
			}
		} else if bucket < 8 {
			r := fmtFix(1.6+rng()*1.1, 1)
			op := fmtFix(0.48+rng()*0.30, 2)
			dur := fmtFix(8.0+rng()*3.5, 2)
			delay := fmtFix(-rng()*10, 2)
			if isStatic {
				midF.WriteString(fmt.Sprintf(`<circle cx="%s" cy="%s" r="%s" fill="#f1f5f9" opacity="%s"/>`, fmtFix(fx, 1), fmtFix(fy0, 1), r, op))
			} else {
				midF.WriteString(fmt.Sprintf(`<g class="flake-mid" style="animation-duration:%ss;animation-delay:%ss"><circle cx="%s" cy="0" r="%s" fill="#f1f5f9" opacity="%s"/></g>`, dur, delay, fmtFix(fx, 1), r, op))
			}
		} else {
			r := fmtFix(2.4+rng()*1.2, 1)
			op := fmtFix(0.68+rng()*0.26, 2)
			dur := fmtFix(5.6+rng()*2.4, 2)
			delay := fmtFix(-rng()*7, 2)
			if isStatic {
				nearF.WriteString(fmt.Sprintf(`<circle cx="%s" cy="%s" r="%s" fill="#ffffff" opacity="%s"/>`, fmtFix(fx, 1), fmtFix(fy0, 1), r, op))
			} else {
				nearF.WriteString(fmt.Sprintf(`<g class="flake-near" style="animation-duration:%ss;animation-delay:%ss"><circle cx="%s" cy="0" r="%s" fill="#ffffff" opacity="%s"/></g>`, dur, delay, fmtFix(fx, 1), r, op))
			}
		}
	}

	// 9. 宽版 4 分区精准对齐底栏胶囊
	footerSvg := ""
	if opts.ShowFooter {
		repoTxt := truncateUnits(title, 18.5)
		starNumTxt := fmtComma(stars)
		commitTxt := fmtComma(data.Commits) + " commits"
		topL := langs
		if len(topL) > 3 {
			topL = topL[:3]
		}

		zone1Svg := `<circle cx="48" cy="555" r="3.5" fill="none" stroke="#38bdf8" stroke-width="1.35"/>` +
			`<circle cx="48" cy="555" r="1.2" fill="#38bdf8"/>` +
			`<text x="58" y="559" text-anchor="start" font-size="12" font-weight="700" font-family="ui-monospace,SFMono-Regular,Menlo,monospace" class="footer-repo">` + escXml(repoTxt) + `</text>`

		starW := 14.0 + float64(len(starNumTxt))*6.8
		commitW := 18.0 + float64(len(commitTxt))*6.8
		z2Gap := 18.0
		z2Start := math.Round(322.0 - (starW+z2Gap+commitW)*0.5)
		starIconX := z2Start + 5
		commitIconX := z2Start + starW + z2Gap + 7
		zone2Svg := fmt.Sprintf(
			`<g transform="translate(%s,554.6)">`+
				`<polygon points="0,-5.4 1.5,-1.8 5.4,-1.6 2.4,0.9 3.3,4.8 0,2.7 -3.3,4.8 -2.4,0.9 -5.4,-1.6 -1.5,-1.8" fill="#f5c142"/>`+
				`</g>`+
				`<text x="%s" y="559" text-anchor="start" font-size="11.4" font-weight="600" font-family="ui-monospace,SFMono-Regular,Menlo,monospace" fill="#f5c142">%s</text>`+
				`<g transform="translate(%s,555)">`+
				`<line x1="-6.5" y1="0" x2="6.5" y2="0" class="footer-icon-stroke" stroke-width="1.3" stroke-linecap="round"/>`+
				`<circle cx="0" cy="0" r="2.7" class="footer-commit-dot" stroke-width="1.3"/>`+
				`</g>`+
				`<text x="%s" y="559" text-anchor="start" font-size="11.4" font-family="ui-monospace,SFMono-Regular,Menlo,monospace" class="footer-text">%s</text>`,
			fmtFix(starIconX, 0),
			fmtFix(z2Start+14, 1), escXml(starNumTxt),
			fmtFix(commitIconX, 0),
			fmtFix(commitIconX+11, 1), escXml(commitTxt),
		)

		type langItem struct {
			color string
			label string
			w     float64
		}
		langItems := make([]langItem, 0, len(topL))
		lTotalW := 0.0
		for _, l := range topL {
			label := fmt.Sprintf("%s %d%%", l.Short, int(math.Round(l.Pct)))
			w := 10.0 + displayUnits(label)*6.5
			langItems = append(langItems, langItem{color: l.Color, label: label, w: w})
			lTotalW += w
		}
		lGap := 18.0
		if len(langItems) >= 3 {
			lGap = 12.0
		}
		if len(langItems) > 1 {
			lTotalW += float64(len(langItems)-1) * lGap
		}
		lx := 543.0 - lTotalW*0.5
		var zone3Buf strings.Builder
		for _, it := range langItems {
			cx := fmtFix(lx+3.2, 1)
			tx := fmtFix(lx+10, 1)
			lx += it.w + lGap
			zone3Buf.WriteString(fmt.Sprintf(
				`<circle cx="%s" cy="555" r="3.2" fill="%s"/>`+
					`<text x="%s" y="559" text-anchor="start" font-size="11" font-family="ui-monospace,SFMono-Regular,Menlo,monospace" class="footer-text">%s</text>`,
				cx, it.color, tx, escXml(it.label),
			))
		}

		var zone4Svg string
		if data.TODO == 0 && data.FIXME == 0 {
			cleanW := 14.0 + 5*6.6
			cs := 715.0 - cleanW*0.5
			zone4Svg = fmt.Sprintf(
				`<path d="M %s 555 L %s 558.5 L %s 551.5" fill="none" stroke="#34d399" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/>`+
					`<text x="%s" y="559" text-anchor="start" font-size="11.2" font-weight="600" font-family="ui-monospace,SFMono-Regular,Menlo,monospace" fill="#34d399">Clean</text>`,
				fmtFix(cs+1, 1), fmtFix(cs+4.5, 1), fmtFix(cs+10.5, 1), fmtFix(cs+14.5, 1),
			)
		} else {
			tStr := strconv.Itoa(data.TODO)
			fStr := strconv.Itoa(data.FIXME)
			tW := 11.0 + float64(len(tStr))*6.6
			fW := 11.0 + float64(len(fStr))*6.6
			z4Gap := 16.0
			z4Start := 715.0 - (tW+z4Gap+fW)*0.5
			tx0 := z4Start + 4
			fx0 := z4Start + tW + z4Gap + 4
			zone4Svg = fmt.Sprintf(
				`<polygon points="%s,550.6 %s,555 %s,559.4 %s,555" fill="#f59e0b"/>`+
					`<text x="%s" y="559" text-anchor="start" font-size="11.2" font-weight="600" font-family="ui-monospace,SFMono-Regular,Menlo,monospace" fill="#fbbf24">%s</text>`+
					`<circle cx="%s" cy="555" r="3.4" fill="#ef4444"/>`+
					`<text x="%s" y="559" text-anchor="start" font-size="11.2" font-weight="600" font-family="ui-monospace,SFMono-Regular,Menlo,monospace" fill="#f87171">%s</text>`,
				fmtFix(tx0, 1), fmtFix(tx0+4, 1), fmtFix(tx0, 1), fmtFix(tx0-4, 1),
				fmtFix(tx0+7.5, 1), escXml(tStr),
				fmtFix(fx0, 1),
				fmtFix(fx0+7.5, 1), escXml(fStr),
			)
		}

		footerSvg = `<g>` +
			`<rect x="24" y="539" width="752" height="32" rx="16" class="footer-pill" stroke-width="1"/>` +
			`<line x1="40" y1="540" x2="760" y2="540" class="footer-bevel" stroke-width="0.9"/>` +
			`<line x1="212" y1="547" x2="212" y2="563" class="footer-div" stroke-width="1"/>` +
			`<line x1="432" y1="547" x2="432" y2="563" class="footer-div" stroke-width="1"/>` +
			`<line x1="654" y1="547" x2="654" y2="563" class="footer-div" stroke-width="1"/>` +
			zone1Svg + zone2Svg + zone3Buf.String() + zone4Svg +
			`</g>`
	}

	waveSpd := opts.WaveSpeed
	if waveSpd < 0.4 {
		waveSpd = 1.0
	}
	waveDur := fmtFix(2.9/waveSpd, 2)

	sleighSvg := ""
	if effectiveFlightMode != "hidden" {
		sleighSvg = buildSleighSvg(data, opts, effectiveFlightMode, isStatic)
	}
	penguins := buildPenguinsSvg(opts, isStatic)

	const darkCss = `
      .card-bg { fill: url(#bgDark); stroke: rgba(148,163,184,0.22); }
      .moon-disc { fill: #fef9c3; }
      .moon-halo { fill: url(#moonHaloDark); }
      .sky-star { opacity: 0.9; }
      .drift-back { fill: #b8cde0; opacity: 0.88; }
      .snow-hill-front { fill: url(#snowHillDark); }
      .trunk-shadow { fill: #334155; opacity: 0.24; }
      .trunk-snow { fill: #f1f7ff; opacity: 0.94; }
      .ice-sheet { fill: url(#iceSheetDark); }
      .ice-sheen { fill: url(#iceSheenDark); }
      .ice-shore-shadow { stroke: #3a6890; opacity: 0.24; }
      .ice-lip { stroke: #f8fbff; opacity: 0.88; }
      .snow-trim { fill: #f1f7ff; stroke: #cbd5e1; stroke-width: 0.45; }
      .fp-groove { stroke: #f0f8ff; opacity: 0.48; stroke-linecap: round; }
      .fp-rim { stroke: #4d7ba3; fill: none; opacity: 0.30; stroke-linecap: round; }
      .fp-snow-collar { fill: #f1f8ff; }
      .callout-bg { fill: rgba(15,23,42,0.78); stroke: rgba(245,193,66,0.58); }
      .callout-text { fill: #fde68a; }
      .footer-pill { fill: rgba(8,16,30,0.72); stroke: rgba(255,255,255,0.18); }
      .footer-bevel { stroke: rgba(255,255,255,0.18); }
      .footer-div { stroke: rgba(226,232,240,0.18); }
      .footer-icon-stroke { stroke: #cbd5e1; }
      .footer-commit-dot { fill: #0f172a; stroke: #cbd5e1; }
      .footer-repo { fill: #f8fafc; }
      .footer-text { fill: #dce6f2; }
    `
	const lightCss = `
      .card-bg { fill: url(#bgLight); stroke: rgba(100,116,139,0.28); }
      .moon-disc { fill: #ffffff; opacity: 0.95; }
      .moon-halo { fill: url(#moonHaloLight); }
      .sky-star { opacity: 0.45; }
      .drift-back { fill: #d7e5f3; }
      .snow-hill-front { fill: url(#snowHillLight); }
      .trunk-shadow { fill: #64748b; opacity: 0.22; }
      .trunk-snow { fill: #ffffff; opacity: 0.98; }
      .ice-sheet { fill: url(#iceSheetLight); }
      .ice-sheen { fill: url(#iceSheenLight); }
      .ice-shore-shadow { stroke: #6a94b8; opacity: 0.22; }
      .ice-lip { stroke: #ffffff; opacity: 0.96; }
      .snow-trim { fill: #ffffff; stroke: #94a3b8; stroke-width: 0.45; }
      .fp-groove { stroke: #ffffff; opacity: 0.66; stroke-linecap: round; }
      .fp-rim { stroke: #628cb3; fill: none; opacity: 0.28; stroke-linecap: round; }
      .fp-snow-collar { fill: #ffffff; }
      .callout-bg { fill: rgba(255,255,255,0.88); stroke: rgba(217,119,6,0.55); }
      .callout-text { fill: #b45309; }
      .footer-pill { fill: rgba(255,255,255,0.84); stroke: rgba(15,23,42,0.14); }
      .footer-bevel { stroke: rgba(255,255,255,0.85); }
      .footer-div { stroke: rgba(15,23,42,0.14); }
      .footer-icon-stroke { stroke: #475569; }
      .footer-commit-dot { fill: #ffffff; stroke: #475569; }
      .footer-repo { fill: #0f172a; }
      .footer-text { fill: #334155; }
    `
	themeCss := darkCss
	switch opts.Theme {
	case "light":
		themeCss = lightCss
	case "auto":
		themeCss = darkCss + "\n@media (prefers-color-scheme: light) { " + lightCss + " }"
	}

	animCss := ""
	if !isStatic {
		animCss = fmt.Sprintf(`
      @keyframes twinkle { 0%%,100%% { opacity: 0.28; } 50%% { opacity: 0.98; } }
      @keyframes garland-wave { 0%%,100%% { opacity: 0.48; } 50%% { opacity: 1; } }
      @keyframes fixme-pulse { 0%%,100%% { opacity: 0.45; } 50%% { opacity: 1; } }
      @keyframes callout-float { 0%%,100%% { transform: translate(420px,114px); } 50%% { transform: translate(420px,110px); } }
      @keyframes star-pulse { 0%%,100%% { opacity: 0.86; } 50%% { opacity: 1; } }
      @keyframes fall-far { 0%% { transform: translate(0px,-16px); } 100%% { transform: translate(%dpx,538px); } }
      @keyframes fall-mid { 0%% { transform: translate(0px,-22px); } 100%% { transform: translate(%dpx,538px); } }
      @keyframes fall-near { 0%% { transform: translate(0px,-28px); } 100%% { transform: translate(%dpx,538px); } }
      @keyframes sleigh-cruise {
        0%% { transform: translate(-340px,82px) scale(0.82); }
        50%% { transform: translate(230px,62px) scale(0.86); }
        100%% { transform: translate(840px,78px) scale(0.82); }
      }
      @keyframes sleigh-bob { 0%%,100%% { transform: translateY(0px) rotate(-1.1deg); } 50%% { transform: translateY(-5px) rotate(1.2deg); } }
      @keyframes deer-gallop-f { 0%%,100%% { transform: rotate(-14deg); } 50%% { transform: rotate(16deg); } }
      @keyframes deer-gallop-b { 0%%,100%% { transform: rotate(14deg); } 50%% { transform: rotate(-16deg); } }
      @keyframes rudolph-pulse { 0%%,100%% { opacity: 0.28; } 50%% { opacity: 0.72; } }
      .twinkle { animation: twinkle 3.8s ease-in-out infinite; }
      .garland-bulb { animation: garland-wave %ss ease-in-out infinite; }
      .fixme-beacon { animation: fixme-pulse 0.9s ease-in-out infinite; }
      .star-callout { animation: callout-float 3.2s ease-in-out infinite; }
      .star-top { animation: star-pulse 2.8s ease-in-out infinite; }
      .sleigh-cruise { animation: sleigh-cruise 18s linear infinite; }
      .sleigh-bob { transform-origin: 120px 10px; animation: sleigh-bob 3.2s ease-in-out infinite; }
      .deer-leg-front { transform-origin: 12px 7px; animation: deer-gallop-f 0.65s ease-in-out infinite; }
      .deer-leg-back { transform-origin: -6px 7px; animation: deer-gallop-b 0.65s ease-in-out infinite; }
      .rudolph-glow { animation: rudolph-pulse 1.4s ease-in-out infinite; }
      .flake-far { animation: fall-far 13s linear infinite; }
      .flake-mid { animation: fall-mid 9s linear infinite; }
      .flake-near { animation: fall-near 6.6s linear infinite; }
      @media (prefers-reduced-motion: reduce) {
        .twinkle,.garland-bulb,.fixme-beacon,.star-callout,.star-top,.sleigh-cruise,.sleigh-bob,.deer-leg-front,.deer-leg-back,.rudolph-glow,.flake-far,.flake-mid,.flake-near,.pg-slide-a,.pg-slide-b,.pg-slide-wing,.pg-slide-feet,.pg-slide-spray,.pg-ice-groove { animation: none !important; }
      }
    `,
			int(math.Round(float64(windDx)*0.55)),
			int(math.Round(float64(windDx)*0.8)),
			windDx,
			waveDur,
		) + penguins.css
	}

	starTopCls := ""
	if !isStatic {
		starTopCls = "star-top"
	}
	safeTitle := escXml(title)

	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 800 580" width="800" height="580" role="img" aria-label="%s repo-tree">
  <defs>
    <linearGradient id="bgDark" x1="0" y1="0" x2="0" y2="1"><stop offset="0%%" stop-color="#070e1c"/><stop offset="65%%" stop-color="#0c172a"/><stop offset="100%%" stop-color="#13223b"/></linearGradient>
    <linearGradient id="bgLight" x1="0" y1="0" x2="0" y2="1"><stop offset="0%%" stop-color="#eaf1fa"/><stop offset="100%%" stop-color="#d8e5f5"/></linearGradient>
    <linearGradient id="pineGrad0" x1="0" y1="0" x2="0" y2="1"><stop offset="0%%" stop-color="#2e9764"/><stop offset="35%%" stop-color="#1e7a50"/><stop offset="75%%" stop-color="#125438"/><stop offset="100%%" stop-color="#07271c"/></linearGradient>
    <linearGradient id="pineGrad1" x1="0" y1="0" x2="0" y2="1"><stop offset="0%%" stop-color="#268758"/><stop offset="40%%" stop-color="#196b45"/><stop offset="80%%" stop-color="#0f472f"/><stop offset="100%%" stop-color="#062017"/></linearGradient>
    <linearGradient id="trunkGrad" x1="0" y1="0" x2="1" y2="0"><stop offset="0%%" stop-color="#382012"/><stop offset="42%%" stop-color="#5b3922"/><stop offset="100%%" stop-color="#382012"/></linearGradient>
    <linearGradient id="starGold" x1="0" y1="0" x2="1" y2="1"><stop offset="0%%" stop-color="#fff6c4"/><stop offset="52%%" stop-color="#f5c142"/><stop offset="100%%" stop-color="#c4820c"/></linearGradient>
    <linearGradient id="sleighBody" x1="0" y1="0" x2="0" y2="1"><stop offset="0%%" stop-color="#dc2626"/><stop offset="100%%" stop-color="#7f1d1d"/></linearGradient>
    <linearGradient id="trailGold" x1="0" y1="0" x2="1" y2="0"><stop offset="0%%" stop-color="#fde68a" stop-opacity="0"/><stop offset="100%%" stop-color="#fef08a" stop-opacity="0.7"/></linearGradient>
    <linearGradient id="trailIce" x1="0" y1="0" x2="1" y2="0"><stop offset="0%%" stop-color="#e0f2fe" stop-opacity="0"/><stop offset="100%%" stop-color="#ffffff" stop-opacity="0.55"/></linearGradient>
    <radialGradient id="moonHaloDark" cx="50%%" cy="50%%" r="50%%"><stop offset="0%%" stop-color="#fef9c3" stop-opacity="0.38"/><stop offset="100%%" stop-color="#fef9c3" stop-opacity="0"/></radialGradient>
    <radialGradient id="moonHaloLight" cx="50%%" cy="50%%" r="50%%"><stop offset="0%%" stop-color="#ffffff" stop-opacity="0.72"/><stop offset="100%%" stop-color="#dbeafe" stop-opacity="0"/></radialGradient>
    <radialGradient id="starHalo" cx="50%%" cy="50%%" r="50%%"><stop offset="0%%" stop-color="#fde047" stop-opacity="0.52"/><stop offset="100%%" stop-color="#fde047" stop-opacity="0"/></radialGradient>
    <linearGradient id="snowHillDark" x1="0" y1="0" x2="0" y2="1"><stop offset="0%%" stop-color="#eef5fd"/><stop offset="100%%" stop-color="#d2e3f4"/></linearGradient>
    <linearGradient id="snowHillLight" x1="0" y1="0" x2="0" y2="1"><stop offset="0%%" stop-color="#ffffff"/><stop offset="100%%" stop-color="#eaf3fc"/></linearGradient>
    <linearGradient id="iceSheetDark" x1="0" y1="0" x2="0" y2="1"><stop offset="0%%" stop-color="#96bedb"/><stop offset="32%%" stop-color="#c3def2"/><stop offset="100%%" stop-color="#a2c7e4"/></linearGradient>
    <linearGradient id="iceSheetLight" x1="0" y1="0" x2="0" y2="1"><stop offset="0%%" stop-color="#c2ddf2"/><stop offset="36%%" stop-color="#e3f1fc"/><stop offset="100%%" stop-color="#cbe2f4"/></linearGradient>
    <linearGradient id="iceSheenDark" x1="0" y1="0" x2="1" y2="0"><stop offset="0%%" stop-color="#ffffff" stop-opacity="0.02"/><stop offset="50%%" stop-color="#f0f9ff" stop-opacity="0.14"/><stop offset="100%%" stop-color="#ffffff" stop-opacity="0.02"/></linearGradient>
    <linearGradient id="iceSheenLight" x1="0" y1="0" x2="1" y2="0"><stop offset="0%%" stop-color="#ffffff" stop-opacity="0.05"/><stop offset="50%%" stop-color="#ffffff" stop-opacity="0.28"/><stop offset="100%%" stop-color="#ffffff" stop-opacity="0.05"/></linearGradient>
    <linearGradient id="penguinReflectGrad" x1="0" y1="0" x2="0" y2="1"><stop offset="0%%" stop-color="#1e293b" stop-opacity="0.48"/><stop offset="100%%" stop-color="#64748b" stop-opacity="0"/></linearGradient>
    <linearGradient id="empBackGrad" x1="0" y1="0" x2="1" y2="1"><stop offset="0%%" stop-color="#2c445f"/><stop offset="32%%" stop-color="#172436"/><stop offset="78%%" stop-color="#0d1522"/><stop offset="100%%" stop-color="#070c14"/></linearGradient>
    <linearGradient id="empBellyGrad" x1="0.2" y1="0" x2="0.8" y2="1"><stop offset="0%%" stop-color="#fef3c7"/><stop offset="18%%" stop-color="#f8fafc"/><stop offset="72%%" stop-color="#e2ecf7"/><stop offset="100%%" stop-color="#9fb8d4"/></linearGradient>
    <linearGradient id="empEarPatch" x1="0" y1="0" x2="1" y2="1"><stop offset="0%%" stop-color="#f59e0b"/><stop offset="52%%" stop-color="#fcd34d"/><stop offset="100%%" stop-color="#fef9c3" stop-opacity="0.2"/></linearGradient>
    <linearGradient id="empFlipperGrad" x1="0" y1="0" x2="1" y2="1"><stop offset="0%%" stop-color="#355170"/><stop offset="48%%" stop-color="#172538"/><stop offset="100%%" stop-color="#0b111c"/></linearGradient>
    <radialGradient id="pgContactGrad" cx="50%%" cy="50%%" r="50%%"><stop offset="0%%" stop-color="#1e293b" stop-opacity="0.38"/><stop offset="68%%" stop-color="#334155" stop-opacity="0.14"/><stop offset="100%%" stop-color="#334155" stop-opacity="0"/></radialGradient>
    <radialGradient id="pgSnowPuff" cx="50%%" cy="50%%" r="50%%"><stop offset="0%%" stop-color="#ffffff" stop-opacity="0.94"/><stop offset="100%%" stop-color="#dbeafe" stop-opacity="0"/></radialGradient>
    <clipPath id="cardClip"><rect width="800" height="580" rx="20"/></clipPath>
    <style>%s
%s</style>
  </defs>
  <g clip-path="url(#cardClip)">
    <rect x="0.75" y="0.75" width="798.5" height="578.5" rx="19.5" class="card-bg" stroke-width="1.5"/>
    <g>%s</g>
    <g><circle cx="668" cy="96" r="88" class="moon-halo"/><circle cx="668" cy="96" r="38" class="moon-disc"/></g>
    %s
    <!-- 上层雪丘（承载圣诞树、煤块与树下礼盒，与下方冰面彻底分隔） -->
    <path d="M 0 490 Q 200 470 400 478 Q 600 470 800 490 L 800 512 L 0 512 Z" class="drift-back"/>
    <path d="M 0 498 Q 190 482 400 484 Q 610 482 800 498 L 800 512 L 0 512 Z" class="snow-hill-front"/>
    <!-- 下方铺满全宽（x=0..800）的简洁冰面，专供滑行企鹅 -->
    <path d="M 0 506 Q 200 503 400 505 Q 600 503 800 506 L 800 580 L 0 580 Z" class="ice-sheet"/>
    <path d="M 0 506 Q 200 503 400 505 Q 600 503 800 506 L 800 580 L 0 580 Z" class="ice-sheen"/>
    <path d="M 0 507.2 Q 200 504.2 400 506.2 Q 600 504.2 800 507.2" fill="none" stroke-width="2.6" class="ice-shore-shadow"/>
    <path d="M 0 506 Q 200 503 400 505 Q 600 503 800 506" fill="none" stroke-width="1.3" class="ice-lip"/>
    <!-- 树根接触阴影与雪堆（稳坐上方雪丘） -->
    <ellipse cx="400" cy="490.5" rx="34" ry="4.6" class="trunk-shadow"/>
    <path d="M 388 464 L 412 464 L 416 490 L 384 490 Z" fill="url(#trunkGrad)"/>
    <ellipse cx="400" cy="490" rx="25" ry="3.6" class="trunk-snow"/>
    <g></g>
    <g>%s</g>
    <g></g>
    <g></g>
    <g>%s</g>
    <g>%s</g>
    <g>%s</g>
    <g>%s</g>
    <g>%s</g>
    <g class="%s" transform="translate(400,%s)">
      <circle r="24" fill="url(#starHalo)"/>
      <polygon points="%s" fill="url(#starGold)" stroke="#b45309" stroke-width="0.9" stroke-linejoin="round"/>
      <circle r="2.2" fill="#fffbeb" opacity="0.9"/>
    </g>
    %s
    <g>%s</g>
    <g>%s</g>
    <g>%s</g>
    <g>%s</g>
    <g pointer-events="none">%s%s%s</g>
    %s
  </g>
</svg>`,
		safeTitle,
		themeCss, animCss,
		skyStarsBuf.String(),
		sleighSvg,
		tierSvgsBuf.String(),
		garlandWiresBuf.String(),
		garlandBulbsBuf.String(),
		ornamentsBuf.String(),
		todoBuf.String(),
		fixmeBuf.String(),
		starTopCls, fmtFix(starCY, 0), strings.Join(starPts, " "),
		starCalloutSvg,
		groundGiftsBuf.String(),
		coalBuf.String(),
		penguins.iceTracksSvg,
		penguins.penguinsSvg,
		farF.String(), midF.String(), nearF.String(),
		footerSvg,
	)

	meta := RenderMeta{
		SkyStarCount:  skyStarCount,
		FlakeCount:    flakeCount,
		TierCount:     tierCount,
		OrnamentCount: ornamentCount,
	}
	return svg, meta
}
