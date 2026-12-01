package service

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"strings"

	"learnos/internal/librarymedia"
)

type shelfMetadata struct {
	title, authors, publisher, description string
	coverMIME                              string
	cover                                  []byte
}

const shelfXMLLimit = 256 << 10
const shelfCoverLimit = 2 << 20

var shelfPDFTitle = regexp.MustCompile(`/Title[\t\r\n ]*\(([^()\\\r\n]{1,600})\)`)
var shelfPDFAuthor = regexp.MustCompile(`/Author[\t\r\n ]*\(([^()\\\r\n]{1,600})\)`)

func readShelfMetadata(data []byte, format string) (shelfMetadata, error) {
	if format == "pdf" {
		if !bytes.HasPrefix(data, []byte("%PDF-")) || !bytes.HasSuffix(bytes.TrimSpace(data), []byte("%%EOF")) {
			return shelfMetadata{}, ErrShelfFormat
		}
		// Classic PDF Info fields may be near either end of the file.
		text := data
		if len(data) > 2<<20 {
			text = bytes.Join([][]byte{data[:1<<20], data[len(data)-(1<<20):]}, []byte("\n"))
		}
		meta := shelfMetadata{}
		if match := shelfPDFTitle.FindSubmatch(text); len(match) == 2 {
			meta.title = string(match[1])
		}
		if match := shelfPDFAuthor.FindSubmatch(text); len(match) == 2 {
			meta.authors = string(match[1])
		}
		return meta, nil
	}
	return readShelfEPUB(data)
}

func readShelfEPUB(data []byte) (shelfMetadata, error) {
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(archive.File) > 20000 {
		return shelfMetadata{}, ErrShelfFormat
	}
	entries := make(map[string]*zip.File, len(archive.File))
	for _, entry := range archive.File {
		if !fs.ValidPath(strings.TrimSuffix(entry.Name, "/")) || strings.Contains(entry.Name, "\\") || entries[entry.Name] != nil {
			return shelfMetadata{}, ErrShelfFormat
		}
		entries[entry.Name] = entry
	}
	var container struct {
		XMLName xml.Name `xml:"container"`
		Paths   []struct {
			Name string `xml:"full-path,attr"`
		} `xml:"rootfiles>rootfile"`
	}
	var book struct {
		XMLName  xml.Name `xml:"package"`
		Metadata struct {
			Title       string   `xml:"title"`
			Creators    []string `xml:"creator"`
			Publisher   string   `xml:"publisher"`
			Description string   `xml:"description"`
			Metas       []struct {
				Name    string `xml:"name,attr"`
				Content string `xml:"content,attr"`
			} `xml:"meta"`
		} `xml:"metadata"`
		Manifest []struct {
			ID         string `xml:"id,attr"`
			Href       string `xml:"href,attr"`
			Properties string `xml:"properties,attr"`
		} `xml:"manifest>item"`
	}
	if string(readShelfZip(entries["mimetype"], 64)) != "application/epub+zip" ||
		xml.Unmarshal(readShelfZip(entries["META-INF/container.xml"], shelfXMLLimit), &container) != nil ||
		len(container.Paths) == 0 ||
		xml.Unmarshal(readShelfZip(entries[container.Paths[0].Name], shelfXMLLimit), &book) != nil {
		return shelfMetadata{}, ErrShelfFormat
	}
	meta := shelfMetadata{
		title: book.Metadata.Title, authors: strings.Join(book.Metadata.Creators, "、"),
		publisher: book.Metadata.Publisher, description: book.Metadata.Description,
	}
	var coverID string
	for _, entry := range book.Metadata.Metas {
		if entry.Name == "cover" {
			coverID = entry.Content
			break
		}
	}
	for _, item := range book.Manifest {
		if !(coverID != "" && item.ID == coverID) && !strings.Contains(" "+strings.Join(strings.Fields(item.Properties), " ")+" ", " cover-image ") {
			continue
		}
		href, err := url.Parse(item.Href)
		if err != nil || href.IsAbs() || href.Host != "" || path.IsAbs(href.Path) {
			continue
		}
		cover := readShelfZip(entries[path.Join(path.Dir(container.Paths[0].Name), href.Path)], shelfCoverLimit)
		if mime, _, _, _, err := librarymedia.Validate(cover); err == nil {
			meta.coverMIME, meta.cover = mime, cover
		}
		break
	}
	return meta, nil
}

func readShelfZip(entry *zip.File, limit uint64) []byte {
	if entry == nil || entry.UncompressedSize64 > limit {
		return nil
	}
	file, err := entry.Open()
	if err != nil {
		return nil
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, int64(limit)+1))
	if err != nil || uint64(len(data)) > limit {
		return nil
	}
	return data
}
