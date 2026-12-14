package store

import (
	"testing"
)

func TestStore(t *testing.T) {
	st, err := New(":memory:")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = st.Close()
	})

	exists, err := st.Exists(1001)

	if err != nil {
		t.Fatal(err)
	}

	if exists == true {
		t.Fatal("shouldnt exist")
	}

	err = st.MarkSent(1001, "PETR", "PETROBRAS (PETR-N2) - Fato relevante", "2026-12-14 10:00:00")

	if err != nil {
		t.Fatal(err)
	}

	exists, err = st.Exists(1001)

	if err != nil {
		t.Fatal(err)
	}

	if exists == false {
		t.Fatal("should exist")
	}

	err = st.MarkSent(1001, "PETR", "PETROBRAS (PETR-N2) - Fato relevante", "2026-12-14 10:00:00")

	if err != nil {
		t.Fatal(err)
	}

}
