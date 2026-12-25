package cast

import (
	"archive/zip"
	"encoding/json"
	"io"
)

// Zip writes a project as a zip file with its lock file, everything inside
// one folder.
func Zip(w io.Writer, folder string, p *Project, lock *Lock) error {
	if err := p.Err(); err != nil {
		return err
	}
	z := zip.NewWriter(w)
	add := func(name string, data []byte, exec bool) error {
		h := &zip.FileHeader{Name: folder + "/" + name, Method: zip.Deflate}
		h.SetMode(0o644)
		if exec {
			h.SetMode(0o755)
		}
		f, err := z.CreateHeader(h)
		if err == nil {
			_, err = f.Write(data)
		}
		return err
	}
	for _, f := range p.Files {
		if err := add(f.Path, f.Data, f.Executable); err != nil {
			return err
		}
	}
	b, err := json.MarshalIndent(lock, "", "  ")
	if err != nil {
		return err
	}
	if err := add(LockFile, append(b, '\n'), false); err != nil {
		return err
	}
	return z.Close()
}
