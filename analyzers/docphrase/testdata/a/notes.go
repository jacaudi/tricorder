package a

import "os"

// Todo is documented with a note.
// TODO: write this. // want `^note TODO: has no owner; write TODO\(owner\): \(Go doc comments: notes\)$`
func Todo() {}

func markers() {
	// FIXME: fix this. // want `^note FIXME: has no owner; write FIXME\(owner\): \(Go doc comments: notes\)$`
	// BUG: breaks. // want `^note BUG: has no owner; write BUG\(owner\): \(Go doc comments: notes\)$`
	// XXX: odd. // want `^note XXX: has no owner; write XXX\(owner\): \(Go doc comments: notes\)$`
	// HACK: ugly. // want `^note HACK: has no owner; write HACK\(owner\): \(Go doc comments: notes\)$`

	//TODO: glued to the slashes. // want `^note TODO: has no owner; write TODO\(owner\): \(Go doc comments: notes\)$`
	//   TODO: indented. // want `^note TODO: has no owner; write TODO\(owner\): \(Go doc comments: notes\)$`
	//	TODO: tab indented. // want `^note TODO: has no owner; write TODO\(owner\): \(Go doc comments: notes\)$`
	// TODO:no space after the colon. // want `^note TODO: has no owner; write TODO\(owner\): \(Go doc comments: notes\)$`
	_ = os.Args // TODO: a trailing comment. // want `^note TODO: has no owner; write TODO\(owner\): \(Go doc comments: notes\)$`

	/* TODO: a block comment. // want `^note TODO: has no owner; write TODO\(owner\): \(Go doc comments: notes\)$` */

	// want +4 `^note FIXME: has no owner; write FIXME\(owner\): \(Go doc comments: notes\)$`
	// want +4 `^note HACK: has no owner; write HACK\(owner\): \(Go doc comments: notes\)$`
	/*
		Notes in a block comment, one per line.
		FIXME: second line.
		  HACK: third line.
		The line above starts a note; this one does not: TODO: x
	*/

	// want +2 `^note TODO: has no owner; write TODO\(owner\): \(Go doc comments: notes\)$`
	/*
	 * TODO: star decorated.
	 */

	/** FIXME: javadoc opener. // want `^note FIXME: has no owner; write FIXME\(owner\): \(Go doc comments: notes\)$` */

	// * TODO: a bullet in a line comment keeps its star.
	/*
	 ** TODO: only one star is stripped.
	 * TODO(uid): has an owner.
	 */

	// TODO(uid): has an owner.
	// BUG(uid): has an owner.
	// TODO(): has an empty owner, which is not the (uid) form but is not this rule's.
	// TODO:
	// TODO:   
	// FIXME
	// FIXME:
	// TODO
	// DEPRECATED: not a note marker.
	// NOTE: not a note marker.
	// WARNING: not a note marker.
	// todo: markers are upper case.
	// Todo: markers are upper case.
	// TODOS: not a marker.
	// TODO : a space before the colon.
	// TODO x: not a marker followed by a colon.
	// see TODO: a marker not at the line start.
	// A line that mentions BUG: in its middle.
	/* TODO: */
	// TODO:	
	// TODO: 
	/* TODO:   */
	/*
	 * FIXME:	
	 */
	/* TODO(uid): has an owner. */
}
