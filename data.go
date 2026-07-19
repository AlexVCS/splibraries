package main

func locationCatalog() []Location {
	return []Location{
		{"obama-main", "President Barack Obama Main Library", "Obama Main", "3745 9th Ave. North, St. Petersburg, FL 33713", "(727) 893-7724", "/assets/images/branches/main.jpg?v=2", 2376},
		{"childs-park", "Childs Park Community Library", "Childs Park", "691 43rd St. South, St. Petersburg, FL 33711", "(727) 893-7714", "/assets/images/branches/childs-park.jpg?v=2", 3427},
		{"james-w-johnson", "James Weldon Johnson Community Library", "Johnson", "1059 18th Ave. South, St. Petersburg, FL 33705", "(727) 893-7113", "/assets/images/branches/johnson.jpg?v=2", 3428},
		{"mirror-lake", "Mirror Lake Community Library", "Mirror Lake", "280 5th St. North, St. Petersburg, FL 33701", "(727) 893-7268", "/assets/images/branches/mirror-lake.jpg?v=2", 3429},
		{"north", "North Community Library", "North", "861 70th Ave. North, St. Petersburg, FL 33702", "(727) 893-7214", "/assets/images/branches/north.jpg?v=2", 3430},
		{"south", "South Community Library", "South", "2300 Roy Hanna Dr. South, St. Petersburg, FL 33712", "(727) 893-7244", "/assets/images/branches/south.jpg?v=2", 3431},
		{"west", "West Community Library at SPC", "West at SPC", "6700 8th Ave. North, St. Petersburg, FL 33710", "(727) 341-7186", "/assets/images/branches/west.jpg?v=2", 3432},
	}
}

func resourceCatalog() []Link {
	return []Link{
		{"cloudLibrary", "Borrow eBooks and digital audiobooks.", "https://ebook.yourcloudlibrary.com/library/spls/Featured", "Library card required"},
		{"hoopla", "Stream movies, music, audiobooks, comics, and more.", "https://www.hoopladigital.com/", "Library card required"},
		{"Libby", "Read eBooks, magazines, and listen to audiobooks.", "https://libbyapp.com/library/pplc", "Library card required"},
		{"TumbleBooks", "Animated, talking picture books for children.", "http://www.tumblebooklibrary.com/autologin.aspx?userid=e2JXUVKXbA6gT636mJMwTg%3d%3d", ""},
		{"ABCmouse", "Early learning activities available inside library locations.", "https://www.abcmouse.com/html5#abc/student_home", "In-library use"},
		{"Ancestry Library", "Genealogy records and family-history research.", "http://www.ancestrylibrary.com/", "In-library use"},
		{"AtoZdatabases", "Business, jobs, and residential directory research.", "https://www.atozdatabases.com/", ""},
		{"Florida Electronic Library", "Statewide journals, newspapers, and reference tools.", "http://www.flelibrary.com/", ""},
		{"Gale Databases", "Research databases for students and lifelong learners.", "http://www.galepages.com/22410_sppl", ""},
		{"LinkedIn Learning", "Video courses for business, technology, and creative skills.", "https://splibraries.libguides.com/linkedinlearning", "Library card required"},
		{"Pronunciator", "Language learning for more than 100 languages.", "http://learning.pronunciator.com/getstarted.php?library_id=19153", ""},
		{"Tampa Bay Times, 1987–current", "Search current and recent local news.", "https://infoweb.newsbank.com/apps/news/user/librarycard/StPetersburgPL", "Library card required"},
		{"Tampa Bay Times, 1901–2009", "Explore the historical newspaper archive.", "https://proquest.com/hnptampabaytimes/historicalnews/?accountid=57754", "Library card required"},
		{"Value Line", "Investment research, ratings, and market data.", "https://jump.valueline.com/BarcodeLogin.aspx?bcode=2&o=research&lp=secure/dashboard", "Library card required"},
	}
}

func serviceCatalog() []Link {
	return []Link{
		{"Ask a Librarian", "Get research help from a Florida librarian.", "https://askalibrarian.org/local.php?LibraryName=St%20Petersburg%20Library%20System&DepartmentNumber=22895", "Live help"},
		{"Reserve a meeting room", "Check availability and request a library meeting space.", "https://splibraries.libcal.com/spaces?lid=639", ""},
		{"Interlibrary loan", "Request material not owned by the local system.", "https://splibraries.libguides.com/ILL2025", ""},
		{"Mobile printing", "Send a print job before visiting the library.", "https://smartalecplus.smartalecprint.com/?ID=StPetersburgFL", ""},
		{"Wi-Fi hotspots", "Learn about borrowing a wireless hotspot.", "https://splibraries.libguides.com/hotspots", ""},
		{"Excel Adult High School", "Earn an accredited high-school diploma online.", "https://splibraries.libguides.com/excel", ""},
		{"Obituary research", "Find local obituary research guidance.", "https://splibraries.libguides.com/obituary", ""},
		{"Yearbook collection", "Explore digitized and physical local yearbooks.", "https://splibraries.libguides.com/yearbooks", ""},
		{"SHINE Medicare counseling", "Free, unbiased Medicare information and counseling.", "https://splibraries.libwizard.com/f/SHINE", "Appointment"},
		{"Take-home storytime bundle", "Request a themed early-literacy storytime kit.", "https://splibraries.libwizard.com/f/storytimebundle", ""},
		{"Pinellas Talking Books Library", "Accessible reading services for eligible patrons.", "http://www.pplc.us/tbl/", ""},
		{"READsquared", "Join reading challenges and track your progress.", "http://splibraries.readsquared.com", ""},
	}
}

func pageCatalog() map[string]Page {
	mission := "Inform. Connect. Empower. The St. Petersburg Library System enhances quality of life by providing comprehensive library services for the St. Petersburg community."
	return map[string]Page{
		"/about":                             {Path: "/about", Title: "A library system for the whole city", Kicker: "About us", Summary: mission, Source: "https://splibraries.org/mission.html", Sections: []Section{{Title: "Our vision", Body: "To enhance quality of life by providing comprehensive library services for the St. Petersburg community."}, {Title: "Our service philosophy", Body: "Programs, resources, and services support education, economy, ecology, equity, efficiency, and engagement across St. Petersburg."}}},
		"/about/mission":                     {Path: "/about/mission", Title: "Mission and philosophy", Kicker: "About us", Summary: mission, Source: "https://splibraries.org/mission.html", Sections: []Section{{Title: "Mission", Body: "Inform. Connect. Empower."}, {Title: "Vision", Body: "Enhance quality of life by providing comprehensive library services for the St. Petersburg community."}, {Title: "Volunteers", Body: "Volunteers are an integral part of the library team and expand the system’s capacity for high-quality service and programming."}}},
		"/about/policies":                    {Path: "/about/policies", Title: "Library policies", Kicker: "Using the library", Summary: "Policies support courteous, prompt, efficient service and protect patrons, staff, buildings, and shared resources.", Source: "https://splibraries.org/policies.html", Sections: []Section{{Title: "Service first", Body: "Customer satisfaction through courteous, prompt, and efficient service is the Library Department’s highest priority."}, {Title: "A shared public space", Body: "Rules and regulations protect library resources, patrons, staff, and buildings while maintaining an atmosphere for reading, study, and participation."}}},
		"/about/code-of-conduct":             {Path: "/about/code-of-conduct", Title: "Code of conduct", Kicker: "Using the library", Summary: "Standards that help keep library spaces safe, welcoming, and useful for everyone.", Source: "https://splibraries.org/conductcode.html", Sections: []Section{{Title: "A welcoming environment", Body: "Patrons are expected to respect other people, library property, and staff directions so everyone can enjoy and safely use the library."}}},
		"/about/computer-access-policy":      {Path: "/about/computer-access-policy", Title: "Computer access policy", Kicker: "Using the library", Summary: "Guidelines for responsible use of public computers and internet access.", Source: "https://splibraries.org/computeraccesspolicy.html", Sections: []Section{{Title: "Shared technology", Body: "Public computers and internet access are shared resources. Time limits, lawful use, privacy awareness, and respect for others apply."}}},
		"/about/administration":              {Path: "/about/administration", Title: "Library administration", Kicker: "About us", Summary: "Information about the administration of the St. Petersburg Library System.", Source: "https://splibraries.org/libraryadmin.html", Sections: []Section{{Title: "City service", Body: "The library system is part of the City of St. Petersburg and works with regional partners to connect residents with information and opportunity."}}},
		"/events":                            {Path: "/events", Title: "What’s happening at the library", Kicker: "Events", Summary: "Browse the live calendar for programs across all St. Petersburg library locations.", Source: "https://splibraries.org/calendar_all_branches.html", Sections: []Section{{Title: "All-library calendar", Body: "The calendar below is provided live by the library’s LibCal service."}}},
		"/audiences/children":                {Path: "/audiences/children", Title: "For children and families", Kicker: "Discover", Summary: "Stories, early learning, homework help, and playful ways to grow a lifelong love of reading.", Source: "https://splibraries.org/children.html", Sections: []Section{{Title: "Read together", Body: "Explore children’s books, TumbleBooks, take-home storytime bundles, and programs for young learners and their families."}}},
		"/audiences/teens":                   {Path: "/audiences/teens", Title: "For teens", Kicker: "Discover", Summary: "Books, learning resources, technology, and spaces for teens to create and connect.", Source: "https://splibraries.org/teens.html", Sections: []Section{{Title: "Make it yours", Body: "Find reading recommendations, research tools, digital media, and programs designed for middle- and high-school students."}}},
		"/audiences/adults":                  {Path: "/audiences/adults", Title: "For adults", Kicker: "Discover", Summary: "Learning, reading, career development, research, and community services at every stage of life.", Source: "https://splibraries.org/adult_programs.html", Sections: []Section{{Title: "Keep discovering", Body: "Join book clubs, learn new skills, stream digital media, research local history, and connect with practical community services."}}},
		"/help":                              {Path: "/help", Title: "How can we help?", Kicker: "Help", Summary: "Start with common questions, contact information, or live research help.", Source: "https://splibraries.org/faqs.html", Sections: []Section{{Title: "Ask a librarian", Body: "Library staff can help with accounts, research, recommendations, services, and using digital resources.", Links: []Link{{Name: "Start a live chat", URL: "https://askalibrarian.org/local.php?LibraryName=St%20Petersburg%20Library%20System&DepartmentNumber=22895"}}}}},
		"/help/faq":                          {Path: "/help/faq", Title: "Frequently asked questions", Kicker: "Help", Summary: "Library cards, renewals, returns, accounts, computers, and more.", Source: "https://splibraries.org/faqs.html", Sections: []Section{{Title: "How do I get a library card?", Body: "Apply through the library and visit a location within 60 days with picture identification and proof of your current address to receive a permanent card."}, {Title: "How do I renew items?", Body: "Use My Account with your library barcode and password to review items, due dates, and eligible renewals."}, {Title: "Where can I return items?", Body: "Materials can be returned to library locations in the Pinellas Public Library Cooperative."}}},
		"/help/contact":                      {Path: "/help/contact", Title: "Contact the library", Kicker: "Help", Summary: "Ask a question, share a comment, suggest an item, or request a recommendation.", Source: "https://splibraries.org/contactus.html", DisplayOnly: true, Sections: []Section{{Title: "This form is display only", Body: "The legacy contact form no longer has a working submission endpoint on the source site. No personal information is collected here.", Links: []Link{{Name: "Ask a Librarian", URL: "https://askalibrarian.org/local.php?LibraryName=St%20Petersburg%20Library%20System&DepartmentNumber=22895"}}}}},
		"/services/meeting-rooms":            simplePage("/services/meeting-rooms", "Meeting rooms", "Request a room for your group or community meeting.", "https://splibraries.org/meetingroom.html"),
		"/services/interlibrary-loan":        displayPage("/services/interlibrary-loan", "Interlibrary loan", "Information formerly collected by the legacy request form is displayed for reference only.", "https://splibraries.org/ILL_form.html", "https://splibraries.libguides.com/ILL2025"),
		"/services/printing":                 simplePage("/services/printing", "Printing", "Print from a library computer or send a mobile print job before you arrive.", "https://splibraries.org/printing.html"),
		"/services/wireless":                 simplePage("/services/wireless", "Wireless internet", "Connect your device to public Wi-Fi at library locations.", "https://splibraries.org/wireless_info.html"),
		"/services/wireless/faq":             simplePage("/services/wireless/faq", "Wireless internet FAQ", "Common answers about connecting devices to library Wi-Fi.", "https://splibraries.org/wireless_faqs.html"),
		"/services/wireless/setup":           simplePage("/services/wireless/setup", "Wireless setup", "General setup guidance for connecting to library Wi-Fi.", "https://splibraries.org/wireless_setup.html"),
		"/services/wireless/troubleshooting": simplePage("/services/wireless/troubleshooting", "Wireless troubleshooting", "Steps to try when your device cannot connect to library Wi-Fi.", "https://splibraries.org/wireless_trouble.html"),
		"/services/computer-classes":         simplePage("/services/computer-classes", "Computer classes", "Build confidence with computers, the internet, and common digital tools.", "https://splibraries.org/computer_classes.html"),
		"/services/obituary-research":        simplePage("/services/obituary-research", "Obituary research", "Guidance for locating obituaries and historical local news.", "https://splibraries.org/obituaries.html"),
		"/services/tax-information":          simplePage("/services/tax-information", "Tax information", "Find federal tax information and available community assistance resources.", "https://splibraries.org/taxes.html"),
		"/services/e-government":             simplePage("/services/e-government", "E-government resources", "Use library technology and guidance to reach public information and online government services.", "https://splibraries.org/egovernment.html"),
		"/services/literacy":                 simplePage("/services/literacy", "Literacy resources", "Connect with adult literacy, tutoring, and learning partners in St. Petersburg.", "https://splibraries.org/literacy.html"),
		"/services/reservations":             displayPage("/services/reservations", "Reservation information", "Legacy reservation information is preserved for reference; use the current LibCal service to make a request.", "https://splibraries.org/reservationupgrade.html", "https://splibraries.libcal.com/spaces?lid=639"),
		"/services/survey":                   displayPage("/services/survey", "Library survey", "The legacy survey is preserved for reference only and does not submit information.", "https://splibraries.org/survey_gateway.html", ""),
		"/discover/book-clubs":               simplePage("/discover/book-clubs", "Book clubs", "Read together and join a community conversation around books.", "https://splibraries.org/book_clubs.html"),
		"/discover/recommendations":          simplePage("/discover/recommendations", "Reading recommendations", "Find newsletters, author alerts, and librarian-curated reading ideas.", "https://splibraries.org/websearch.html"),
		"/about/friends/west":                displayPage("/about/friends/west", "Friends of the West Community Library", "Friends information and membership material preserved from the public site.", "https://splibraries.org/FOL_West.html", ""),
		"/about/partners/pinellas-libraries": simplePage("/about/partners/pinellas-libraries", "Pinellas County libraries", "Explore public libraries throughout Pinellas County.", "https://splibraries.org/pinellas_libraries.html"),
		"/about/partners/area-libraries":     simplePage("/about/partners/area-libraries", "Other area libraries", "Nearby academic, municipal, and specialized library partners.", "https://splibraries.org/other_libraries.html"),
	}
}

func simplePage(path, title, summary, source string) Page {
	return Page{Path: path, Title: title, Kicker: "Library information", Summary: summary, Source: source, Sections: []Section{{Title: title, Body: summary + " Follow the current service links on this site or contact a library location for assistance."}}}
}

func displayPage(path, title, summary, source, current string) Page {
	p := Page{Path: path, Title: title, Kicker: "Legacy information", Summary: summary, Source: source, DisplayOnly: true, Sections: []Section{{Title: "Display only", Body: "This page preserves public information from the legacy library site. Submission is unavailable and no personal information is collected."}}}
	if current != "" {
		p.Sections[0].Links = []Link{{Name: "Open the current official service", URL: current}}
	}
	return p
}

func legacyAliases() map[string]string {
	return map[string]string{
		"/index.html": "/", "/main_library.html": "/locations/obama-main", "/childs_library.html": "/locations/childs-park", "/johnson_library.html": "/locations/james-w-johnson", "/mirror_library.html": "/locations/mirror-lake", "/north_library.html": "/locations/north", "/south_library.html": "/locations/south", "/west_library.html": "/locations/west", "/west.html": "/locations/west",
		"/calendar_all_branches.html": "/events", "/children.html": "/audiences/children", "/teens.html": "/audiences/teens", "/adult_programs.html": "/audiences/adults", "/mission.html": "/about/mission", "/policies.html": "/about/policies", "/conductcode.html": "/about/code-of-conduct", "/computeraccesspolicy.html": "/about/computer-access-policy", "/libraryadmin.html": "/about/administration", "/faqs.html": "/help/faq", "/contactus.html": "/help/contact", "/download.html": "/resources", "/meetingroom.html": "/services/meeting-rooms", "/ILL_form.html": "/services/interlibrary-loan", "/printing.html": "/services/printing", "/wireless_info.html": "/services/wireless", "/wireless_faqs.html": "/services/wireless/faq", "/wireless_setup.html": "/services/wireless/setup", "/wireless_trouble.html": "/services/wireless/troubleshooting", "/computer_classes.html": "/services/computer-classes", "/obituaries.html": "/services/obituary-research", "/taxes.html": "/services/tax-information", "/egovernment.html": "/services/e-government", "/literacy.html": "/services/literacy", "/reservationupgrade.html": "/services/reservations", "/survey_gateway.html": "/services/survey", "/book_clubs.html": "/discover/book-clubs", "/websearch.html": "/discover/recommendations", "/FOL_West.html": "/about/friends/west", "/pinellas_libraries.html": "/about/partners/pinellas-libraries", "/other_libraries.html": "/about/partners/area-libraries",
	}
}
