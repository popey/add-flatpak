package setup

import (
	"bufio"
	"os"
	"strings"
)

type OSRelease struct {
	ID              string
	IDLike          []string
	Name            string
	VersionID       string
	VersionCodename string
	UbuntuCodename  string
}

func ReadOSRelease(path string) (OSRelease, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return OSRelease{}, err
	}
	return ParseOSRelease(string(data)), nil
}

func ParseOSRelease(content string) OSRelease {
	values := make(map[string]string)
	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		values[key] = unquoteOSReleaseValue(value)
	}

	return OSRelease{
		ID:              values["ID"],
		IDLike:          strings.Fields(values["ID_LIKE"]),
		Name:            values["NAME"],
		VersionID:       values["VERSION_ID"],
		VersionCodename: values["VERSION_CODENAME"],
		UbuntuCodename:  values["UBUNTU_CODENAME"],
	}
}

func unquoteOSReleaseValue(value string) string {
	value = strings.TrimSpace(value)
	if len(value) >= 2 {
		first := value[0]
		last := value[len(value)-1]
		if (first == '"' && last == '"') || (first == '\'' && last == '\'') {
			value = value[1 : len(value)-1]
		}
	}
	value = strings.ReplaceAll(value, `\"`, `"`)
	value = strings.ReplaceAll(value, `\\`, `\`)
	return value
}

func (o OSRelease) IsUbuntu() bool {
	return o.ID == "ubuntu"
}
