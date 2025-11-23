import Alpine from 'alpinejs'
import test from './test'
import header from './header'
import control_hdr from './control_hdr'
import tablevw from './tablevw'
import loaddbvw from './loaddbvw'
import auditvw from './auditvw'
import createauditvw from './createauditvw'
import auditinfo from './auditinfo'
import menuItemsEditor from './menuitemseditor'
import multidb_tool from './multidbtool'

Alpine.data('test', test)
Alpine.data('header', header)
Alpine.data('cntrl_hdr', control_hdr)
Alpine.data('tablevw', tablevw)
Alpine.data('loaddbvw', loaddbvw)
Alpine.data('auditvw', auditvw)
Alpine.data('createauditvw', createauditvw)
Alpine.data('auditinfo', auditinfo)
Alpine.data('menuItemsEditor', menuItemsEditor)
Alpine.data('multidb_tool', multidb_tool)

window.Alpine = Alpine

Alpine.start()
//htmx.config.disableInheritance = true;

console.log("Release the hounds!!......again!!...");
