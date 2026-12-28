import XCTest
import SwiftTreeSitter
import TreeSitterCairo

final class TreeSitterCairoTests: XCTestCase {
    func testCanLoadGrammar() throws {
        let parser = Parser()
        let language = Language(language: tree_sitter_cairo())
        XCTAssertNoThrow(try parser.setLanguage(language),
                         "Error loading Cairo grammar")
    }
}
