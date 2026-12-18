package transitive_import

import "relay"

func TypePackageNotImported() bool {
	// lint:exhaustive
	switch relay.Category() { // want `^values of helpers\.Category can't be found because helpers isn't imported$`
	}

	return false
}
