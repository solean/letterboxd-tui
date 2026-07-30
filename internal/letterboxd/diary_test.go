package letterboxd

import "testing"

func TestParseDiary(t *testing.T) {
	html := `
	<table>
		<tr class="diary-entry-row">
			<td class="col-monthdate"><span class="month">Jan</span><span class="year">2024</span></td>
			<td class="col-daydate"><span class="daydate">5</span></td>
			<td><h2 class="name"><a href="/film/inception/">Inception</a></h2></td>
			<td class="col-rating"><span class="rating">★★★★</span></td>
			<td class="js-td-rewatch icon-status-on"></td>
			<td class="js-td-review"><a href="/review"></a></td>
		</tr>
		<tr class="diary-entry-row">
			<td class="col-daydate"><span class="daydate">6</span></td>
			<td><h2 class="name"><a href="/film/memento/">Memento</a></h2></td>
		</tr>
	</table>`
	doc := docFromHTML(t, html)
	entries, err := parseDiary(doc)
	if err != nil {
		t.Fatalf("parseDiary error: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	if entries[0].Date != "Jan 5 2024" || entries[0].FilmURL != BaseURL+"/film/inception/" {
		t.Fatalf("unexpected first entry: %+v", entries[0])
	}
	if !entries[0].Rewatch || !entries[0].Review {
		t.Fatalf("expected rewatch/review true: %+v", entries[0])
	}
	if entries[1].Date != "Jan 6 2024" || entries[1].Title != "Memento" {
		t.Fatalf("unexpected second entry: %+v", entries[1])
	}
}

func TestParseDiaryCurrentMarkup(t *testing.T) {
	html := `
	<table>
		<tr class="diary-entry-row viewing-poster-container" data-object-name="review">
			<td class="col-monthdate"><div class="monthdate"><a class="month">Jul</a><a class="year">2026</a></div></td>
			<td class="col-daydate"><a class="daydate" href="/karsten/diary/films/for/2026/07/15/">15</a></td>
			<td class="col-production js-td-production">
				<div class="react-component figure" data-item-link="/film/the-odyssey-2026/"></div>
				<h2 class="primaryname prettify"><a href="/karsten/film/the-odyssey-2026/">The Odyssey</a></h2>
			</td>
			<td class="col-rating"><span class="rating rated-8">★★★★</span></td>
			<td class="js-td-rewatch icon-status-off"></td>
			<td class="js-td-review"><a href="/karsten/film/the-odyssey-2026/"></a></td>
		</tr>
	</table>`

	entries, err := parseDiary(docFromHTML(t, html))
	if err != nil {
		t.Fatalf("parseDiary error: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	entry := entries[0]
	if entry.Date != "Jul 15 2026" || entry.Title != "The Odyssey" {
		t.Fatalf("unexpected entry details: %+v", entry)
	}
	if entry.FilmURL != BaseURL+"/film/the-odyssey-2026/" {
		t.Fatalf("unexpected film URL: %q", entry.FilmURL)
	}
	if entry.Rating != "★★★★" || entry.Rewatch || !entry.Review {
		t.Fatalf("unexpected entry flags: %+v", entry)
	}
}
