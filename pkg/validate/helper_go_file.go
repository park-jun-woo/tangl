//ff:type feature=tangl type=model
//ff:what HelperGoFile — the name of the shared helper file generated into every TANGL package directory
package validate

// HelperGoFile is the file name of the helper Go file that generation
// (tango.Translate) writes into every TANGL package directory, beside the
// documents' own Go files. It is the one place the name is spelled: tango
// writes the file under this name and the reserved-file-name check
// (reservedFileProblem, TGV-038) keeps a document from generating it. It
// lives here and not in gen because gen's tests import validate.
const HelperGoFile = "tangl_helpers.go"
