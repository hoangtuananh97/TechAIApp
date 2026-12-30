package nodes

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"localai/internal/flow"
	"localai/internal/idcard"
	"localai/internal/lang"
	"localai/internal/parsers"
)

func idRead(reader Reader) flow.Definition {
	return flow.Definition{
		Manifest: docNode(flow.Manifest{Type: "id.read", Icon: "scan-text", Title: "Đọc căn cước", About: "Ảnh một mặt thẻ thành các mục",
			Inputs:  one("f", "Ảnh", flow.File),
			Outputs: []flow.Output{{ID: "d", Title: "Một mặt thẻ", Kind: flow.JSON}}}),
		Run: func(ctx context.Context, c *flow.Call) (map[string]flow.Value, error) {
			_, b, err := c.Open(c.In["f"])
			if err != nil {
				return nil, err
			}
			lines, _, err := reader.Words(ctx, b)
			var side idcard.Side
			switch p := (*parsers.Error)(nil); {
			case err == nil:
				side = idcard.Read(lines)
			case errors.As(err, &p) && slices.Contains([]string{parsers.CodePicture, parsers.CodePixels, parsers.CodeNoWords}, p.Code):
				side = idcard.Side{Values: map[idcard.Field]string{}, Trouble: idcard.Unreadable}
			case p != nil && p.Code == parsers.CodeScanned: // no photo can be read on this computer, and a table of unread photos would not say why
				f := flow.Fail(p.Code)
				f.Halt = true
				return nil, f
			case p != nil && slices.Contains([]string{parsers.CodeCrashed, parsers.CodeTime, parsers.CodeMemory}, p.Code):
				return nil, &flow.Failure{Code: p.Code} // the reader stumbled, not the photo: not final, so it is read again
			default:
				return nil, told(err)
			}
			raw, err := json.Marshal(side)
			if err != nil {
				return nil, err
			}
			v, _ := flow.NewValue(flow.JSON, raw)
			return out("d", v), nil
		},
	}
}

func idTable() flow.Definition {
	return flow.Definition{
		Manifest: docNode(flow.Manifest{Type: "id.table", Icon: "table", Title: "Ghép hai mặt", About: "Hai mặt của một thẻ thành một dòng",
			Inputs: []flow.Port{{ID: "r", Title: "Các mặt thẻ", Kinds: []flow.Kind{flow.JSON}, List: true, Gaps: true},
				{ID: "f", Title: "Các ảnh", Kinds: []flow.Kind{flow.File}, List: true, Gaps: true, Some: true}},
			Outputs: []flow.Output{{ID: "b", Title: "Bảng", Kind: flow.Table}}}),
		Run: func(_ context.Context, c *flow.Call) (map[string]flow.Value, error) {
			sides, photos := c.In["r"].Items, c.In["f"].Items
			if len(sides) != len(photos) {
				return nil, flow.Fail("list_length")
			}
			var shots []idcard.Shot
			for i, v := range sides {
				var s idcard.Shot
				if f := photos[i].Files(); len(f) == 1 {
					s.File = f[0].Name
				}
				if v.Gap == "" && (v.Into(&s.Side) != nil || s.Side == nil || !s.Side.Valid()) {
					return nil, flow.Fail("unexpected")
				}
				shots = append(shots, s)
			}
			var g flow.Grid
			for _, f := range idcard.Fields {
				g.Columns = append(g.Columns, idcard.Title(f))
				if f == idcard.Number {
					g.Columns = append(g.Columns, lang.T("Mã số thuế"))
				}
			}
			g.Columns = append(g.Columns, lang.T("Độ tin cậy (%)"), lang.T("Đã đối chiếu"), lang.T("Cần xem lại"), lang.T("Tệp ảnh"))
			for _, r := range idcard.Merge(shots) {
				var row []any
				add := func(text string) {
					if text == "" { // what was not read stays an empty cell
						row = append(row, nil)
						return
					}
					row = append(row, text)
				}
				for _, f := range idcard.Fields {
					add(r.Values[f])
					if f == idcard.Number {
						add(r.Tax)
					}
				}
				row = append(row, float64(r.Sure))
				add(strings.Join(r.Checked, ", "))
				add(strings.Join(r.Look, "; "))
				add(strings.Join(r.Files, ", "))
				g.Rows = append(g.Rows, row)
			}
			return tables("b", g)
		},
	}
}
